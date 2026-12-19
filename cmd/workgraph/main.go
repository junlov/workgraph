// Command workgraph checks a workgraph knowledge base and exports resumes.
//
//	workgraph check <records_dir|kb.yaml> [--schema file] [--assembled-out kb.yaml]
//	workgraph resolve <records_dir|kb.yaml> [--resume RES-id] [--select file] [--jd jd.txt] [--out resolved.json]
//	workgraph export <records_dir|kb.yaml> [--resume RES-id] --format rendercv|markdown|json-resume [--out file] [--jd jd.txt] [--manifest manifest.json]
//	workgraph export <resolved.json> [--format ...] [--out file]
//	workgraph snapshot <records_dir|kb.yaml> [--resume RES-id] [--select file] [--jd jd.txt] --out <folder>
//	workgraph approve <records_dir|kb.yaml> WORDING... | --resume RES-id | --select file | --list
//	workgraph ats <resume.pdf> [--jd jd.txt] [--kb records_dir|kb.yaml] [--keywords file.yaml] [--json]
//	workgraph rename <records_dir|kb.yaml> OLD-id NEW-id [--dry-run]
//	workgraph exporters
package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/junlov/workgraph/pkg/workgraph"
)

func usage() {
	fmt.Fprintf(os.Stderr, `workgraph %s - workgraph knowledge base checker and resume exporter

Usage:
  workgraph check <records_dir|kb.yaml> [--schema schema.json] [--assembled-out kb.yaml]
  workgraph resolve <records_dir|kb.yaml> [--resume RES-id] [--select file] [--jd jd.txt] [--out resolved.json]
  workgraph export <records_dir|kb.yaml> [--resume RES-id] [--format %s] [--out file] [--jd jd.txt] [--manifest manifest.json]
  workgraph export <resolved.json> [--format ...] [--out file]
  workgraph snapshot <records_dir|kb.yaml> [--resume RES-id] [--select file] [--jd jd.txt] --out <folder>
  workgraph approve <records_dir|kb.yaml> WORDING... | --resume RES-id | --select file | --list
  workgraph ats <resume.pdf> [--jd jd.txt] [--kb records_dir|kb.yaml] [--keywords file.yaml] [--sections A,B] [--json]
  workgraph rename <records_dir|kb.yaml> OLD-id NEW-id [--dry-run]
  workgraph exporters
`, workgraph.Version, strings.Join(workgraph.ListExporters(), "|"))
}

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	var code int
	switch os.Args[1] {
	case "check":
		code = cmdCheck(os.Args[2:])
	case "resolve":
		code = cmdResolve(os.Args[2:])
	case "export":
		code = cmdExport(os.Args[2:])
	case "approve":
		code = cmdApprove(os.Args[2:])
	case "snapshot":
		code = cmdSnapshot(os.Args[2:])
	case "ats":
		code = cmdATS(os.Args[2:])
	case "rename":
		code = cmdRename(os.Args[2:])
	case "exporters":
		for _, n := range workgraph.ListExporters() {
			e, _ := workgraph.GetExporter(n)
			fmt.Printf("%s (%s)\n", n, e.Extension())
		}
	case "version", "--version", "-v":
		fmt.Println("workgraph", workgraph.Version)
	case "help", "--help", "-h":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n", os.Args[1])
		usage()
		code = 2
	}
	os.Exit(code)
}

// reorder moves the positional argument to the end so flags may follow it.
func reorder(args []string) []string {
	var flags, pos []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if strings.HasPrefix(a, "-") && a != "-" {
			flags = append(flags, a)
			if !strings.Contains(a, "=") && i+1 < len(args) && takesValue(a) {
				flags = append(flags, args[i+1])
				i++
			}
			continue
		}
		pos = append(pos, a)
	}
	return append(flags, pos...)
}

var boolFlags = map[string]bool{"--json": true, "-json": true, "--no-validate": true, "--dry-run": true, "-dry-run": true, "--list": true, "-list": true}

func takesValue(flagName string) bool { return !boolFlags[flagName] }

func loadValid(path, schema string, quiet bool) (workgraph.KB, bool) {
	res := workgraph.Validate(path, &workgraph.ValidateOptions{SchemaPath: schema})
	if !quiet || !res.OK() {
		for _, e := range res.Errors {
			fmt.Fprintln(os.Stderr, "ERROR", e)
		}
		if !res.SchemaOK {
			fmt.Fprintln(os.Stderr, "JSON Schema validation failed:\n"+res.SchemaOutput)
		}
	}
	if res.OK() {
		for _, w := range res.Warnings {
			fmt.Fprintln(os.Stderr, "WARNING", w)
		}
	}
	return res.KB, res.OK()
}

func count(n int, noun string) string {
	if n != 1 {
		noun += "s"
	}
	return fmt.Sprintf("%d %s", n, noun)
}

// pickResume returns the --resume value, or the only resume when the flag is left out.
func pickResume(kb workgraph.KB, flagValue string) (string, bool) {
	if flagValue != "" {
		return flagValue, true
	}
	resumes, _ := kb["resumes"].(map[string]any)
	ids := sortedAnyKeys(resumes)
	if len(ids) == 1 {
		return ids[0], true
	}
	fmt.Fprintln(os.Stderr, "choose a resume with --resume; available:", strings.Join(ids, ", "))
	return "", false
}

func cmdCheck(args []string) int {
	fs := flag.NewFlagSet("check", flag.ContinueOnError)
	schema := fs.String("schema", "", "JSON Schema file (default: embedded schema)")
	assembled := fs.String("assembled-out", "", "write the assembled knowledge base as one YAML file")
	if err := fs.Parse(reorder(args)); err != nil {
		return 2
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: workgraph check <records_dir|kb.yaml>")
		return 2
	}
	path := fs.Arg(0)
	if _, err := os.Stat(path); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		return 1
	}
	res := workgraph.Validate(path, &workgraph.ValidateOptions{SchemaPath: *schema})
	kb := res.KB
	if *assembled != "" {
		if err := workgraph.WriteAssembled(kb, *assembled); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
	}
	fmt.Println("Knowledge base:", path)
	var counts []string
	for _, c := range kb.Collections(nil) {
		if c.Singleton {
			n := 0
			if kb[c.Key] != nil {
				n = 1
			}
			counts = append(counts, fmt.Sprintf("%s=%d", c.Key, n))
			continue
		}
		m, _ := kb[c.Key].(map[string]any)
		counts = append(counts, fmt.Sprintf("%s=%d", c.Key, len(m)))
	}
	fmt.Println("  records: " + strings.Join(counts, ", "))
	if tax, ok := kb["taxonomy"].(map[string]any); ok {
		var parts []string
		for _, k := range sortedAnyKeys(tax) {
			if l, ok := tax[k].([]any); ok {
				parts = append(parts, fmt.Sprintf("%s=%d", k, len(l)))
			}
		}
		if len(parts) == 0 {
			fmt.Println("  taxonomy: empty")
		} else {
			fmt.Println("  taxonomy: " + strings.Join(parts, ", "))
		}
	} else {
		fmt.Println("  taxonomy: none (open category fields accept any non-empty string)")
	}
	status := "PASS"
	if !res.SchemaOK {
		status = "FAIL"
	}
	fmt.Printf("[%s] JSON Schema validation\n", status)
	if !res.SchemaOK {
		fmt.Println(res.SchemaOutput)
	}
	for _, e := range res.Errors {
		fmt.Println("ERROR", e)
	}
	for _, w := range res.Warnings {
		fmt.Println("WARNING", w)
	}
	fmt.Printf("%s, %s\n", count(res.ErrorCount(), "error"), count(len(res.Warnings), "warning"))
	if res.OK() {
		return 0
	}
	return 1
}

func cmdRename(args []string) int {
	fs := flag.NewFlagSet("rename", flag.ContinueOnError)
	dryRun := fs.Bool("dry-run", false, "report what would change without writing")
	if err := fs.Parse(reorder(args)); err != nil {
		return 2
	}
	if fs.NArg() != 3 {
		fmt.Fprintln(os.Stderr, "usage: workgraph rename <records_dir|kb.yaml> OLD-id NEW-id [--dry-run]")
		return 2
	}
	res, err := workgraph.Rename(fs.Arg(0), fs.Arg(1), fs.Arg(2), *dryRun)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		return 1
	}
	verb := "renamed"
	if *dryRun {
		verb = "would rename"
	}
	fmt.Printf("%s %s -> %s: %s, %s\n", verb, fs.Arg(1), fs.Arg(2), count(len(res.Files), "file"), count(res.Refs, "reference"))
	for _, f := range res.Files {
		fmt.Println("  " + f)
	}
	if len(res.Mentions) > 0 {
		fmt.Println("text that still names the old id (not changed):")
		for _, m := range res.Mentions {
			fmt.Println("  " + m)
		}
	}
	return 0
}

func sortedAnyKeys(m map[string]any) []string {
	var ks []string
	for k := range m {
		ks = append(ks, k)
	}
	for i := range ks {
		for j := i + 1; j < len(ks); j++ {
			if ks[j] < ks[i] {
				ks[i], ks[j] = ks[j], ks[i]
			}
		}
	}
	return ks
}

func readJD(path string) (string, error) {
	if path == "" {
		return "", nil
	}
	b, err := os.ReadFile(path)
	return string(b), err
}

func writeOut(path string, data []byte) error {
	if path == "-" {
		_, err := os.Stdout.Write(data)
		return err
	}
	if dir := filepath.Dir(path); dir != "" {
		_ = os.MkdirAll(dir, 0o755)
	}
	return os.WriteFile(path, data, 0o644)
}

func cmdResolve(args []string) int {
	fs := flag.NewFlagSet("resolve", flag.ContinueOnError)
	resume := fs.String("resume", "", "resume id, e.g. RES-fde-ai (may be left out when there is only one)")
	selectPath := fs.String("select", "", "optional selection file: the headline, summary and bullets for one job")
	jd := fs.String("jd", "", "optional job description text file")
	out := fs.String("out", "-", "output resolved JSON (default stdout)")
	schema := fs.String("schema", "", "JSON Schema file")
	if err := fs.Parse(reorder(args)); err != nil {
		return 2
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: workgraph resolve <records_dir|kb.yaml> [--resume RES-id]")
		return 2
	}
	kb, ok := loadValid(fs.Arg(0), *schema, true)
	if !ok {
		return 1
	}
	sel, code := choose(kb, resume, *selectPath)
	if code != 0 {
		return code
	}
	jdText, err := readJD(*jd)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	res, err := workgraph.ResolveSelected(kb, *resume, jdText, nil, sel)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		return 1
	}
	warnUnapproved(kb, res)
	b, _ := json.MarshalIndent(res, "", "  ")
	if err := writeOut(*out, append(b, '\n')); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}

func cmdExport(args []string) int {
	fs := flag.NewFlagSet("export", flag.ContinueOnError)
	resume := fs.String("resume", "", "resume id, e.g. RES-fde-ai (may be left out when there is only one)")
	selectPath := fs.String("select", "", "optional selection file: the headline, summary and bullets for one job")
	format := fs.String("format", "rendercv", "export format: "+strings.Join(workgraph.ListExporters(), ", "))
	out := fs.String("out", "", "output file (default <resume>.<ext>; '-' for stdout)")
	jd := fs.String("jd", "", "optional job description text file used to rank achievements")
	manifest := fs.String("manifest", "", "write the manifest JSON listing the records used")
	schema := fs.String("schema", "", "JSON Schema file")
	if err := fs.Parse(reorder(args)); err != nil {
		return 2
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: workgraph export <records_dir|kb.yaml> [--resume RES-id] [--format ...]")
		return 2
	}
	exp, err := workgraph.GetExporter(*format)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	res, err := workgraph.LoadResolved(fs.Arg(0))
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		return 1
	}
	if res != nil {
		if *resume != "" || *jd != "" || *selectPath != "" {
			fmt.Fprintf(os.Stderr, "error: %s is already resolved; --resume, --jd and --select need the records\n", fs.Arg(0))
			return 2
		}
		*resume = res.ResumeID
	} else {
		kb, ok := loadValid(fs.Arg(0), *schema, true)
		if !ok {
			return 1
		}
		sel, code := choose(kb, resume, *selectPath)
		if code != 0 {
			return code
		}
		jdText, err := readJD(*jd)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		if res, err = workgraph.ResolveSelected(kb, *resume, jdText, nil, sel); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			return 1
		}
		warnUnapproved(kb, res)
	}
	data, err := exp.Export(res)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	outPath := *out
	if outPath == "" {
		outPath = *resume + exp.Extension()
	}
	if err := writeOut(outPath, data); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if *manifest != "" {
		m := res.Manifest
		b, _ := json.MarshalIndent(map[string]any{
			"resume": m.Resume, "focus": m.Focus, "jd_ranking": m.JDRanking, "included": m.Included,
			"bullets": m.Bullets, "texts_sha256": m.Texts, "wordings": m.Wordings, "left_out": m.LeftOut, "jd_ranking_by_owner": m.JDRankingByOwner,
			"jd": nilIfEmptyStr(*jd), "format": *format, "output": outPath, "output_sha256": sha(data),
		}, "", "  ")
		if err := writeOut(*manifest, append(b, '\n')); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
	}
	if outPath != "-" {
		inc := res.Manifest.Included
		var parts []string
		for _, k := range []string{"persons", "companies", "roles", "achievements", "projects", "skills", "certifications", "education", "languages"} {
			parts = append(parts, fmt.Sprintf("%s=%d", k, len(inc[k])))
		}
		fmt.Printf("exported %s (%s) -> %s\n", *resume, *format, outPath)
		fmt.Printf("included: %s; left out=%d\n", strings.Join(parts, ", "), len(res.Manifest.LeftOut))
	}
	return 0
}

func cmdSnapshot(args []string) int {
	fs := flag.NewFlagSet("snapshot", flag.ContinueOnError)
	resume := fs.String("resume", "", "resume id, e.g. RES-fde-ai (may be left out when there is only one)")
	selectPath := fs.String("select", "", "optional selection file: the headline, summary and bullets for one job")
	jd := fs.String("jd", "", "optional job description text file; ranks achievements and is copied to job.txt")
	out := fs.String("out", "", "folder for this application")
	if err := fs.Parse(reorder(args)); err != nil {
		return 2
	}
	if fs.NArg() != 1 || *out == "" {
		fmt.Fprintln(os.Stderr, "usage: workgraph snapshot <records_dir|kb.yaml> [--resume RES-id] [--select file] [--jd jd.txt] --out <folder>")
		return 2
	}
	kb, ok := loadValid(fs.Arg(0), "", true)
	if !ok {
		return 1
	}
	sel, code := choose(kb, resume, *selectPath)
	if code != 0 {
		return code
	}
	var jdText []byte
	if *jd != "" {
		var err error
		if jdText, err = os.ReadFile(*jd); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			return 1
		}
	}
	if err := workgraph.SnapshotSelected(kb, *resume, jdText, sel, *out); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		return 1
	}
	fmt.Printf("saved %s -> %s\n", *resume, *out)
	return 0
}

// choose reads the selection, if any, and settles which resume to use.
func choose(kb workgraph.KB, resume *string, selectPath string) (*workgraph.Selection, int) {
	var sel *workgraph.Selection
	if selectPath != "" {
		var err error
		if sel, err = workgraph.LoadSelection(selectPath); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			return nil, 1
		}
		if *resume == "" {
			*resume = sel.Resume
		}
	}
	var ok bool
	if *resume, ok = pickResume(kb, *resume); !ok {
		return nil, 2
	}
	return sel, 0
}

func warnUnapproved(kb workgraph.KB, res *workgraph.ResolvedResume) {
	for _, w := range workgraph.Unapproved(kb, res.Manifest.Wordings) {
		fmt.Fprintln(os.Stderr, "WARNING not approved:", w.Name)
	}
}

// stdinIsTerminal is a variable so that tests can stand in for a person.
var stdinIsTerminal = func() bool {
	fi, err := os.Stdin.Stat()
	return err == nil && fi.Mode()&os.ModeCharDevice != 0
}

func cmdApprove(args []string) int {
	fs := flag.NewFlagSet("approve", flag.ContinueOnError)
	resume := fs.String("resume", "", "approve what this resume prints")
	selectPath := fs.String("select", "", "with a selection file: approve what its resume then prints")
	list := fs.Bool("list", false, "list what is not approved, and change nothing")
	if err := fs.Parse(reorder(args)); err != nil {
		return 2
	}
	names := fs.Args()
	byResume := *resume != "" || *selectPath != ""
	if len(names) == 0 || (len(names) > 1) == byResume && !*list || *list && len(names) > 1 {
		fmt.Fprintln(os.Stderr, `usage: workgraph approve <records_dir|kb.yaml> WORDING...
       workgraph approve <records_dir|kb.yaml> --resume RES-id | --select file
       workgraph approve <records_dir|kb.yaml> --list [--resume RES-id | --select file]`)
		return 2
	}
	path, names := names[0], names[1:]
	kb, ok := loadValid(path, "", true)
	if !ok {
		return 1
	}
	wordings := workgraph.AllWordings(kb)
	if byResume {
		sel, code := choose(kb, resume, *selectPath)
		if code != 0 {
			return code
		}
		res, err := workgraph.ResolveSelected(kb, *resume, "", nil, sel)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			return 1
		}
		wordings = res.Manifest.Wordings
	}
	if len(names) > 0 {
		var chosen []workgraph.Wording
		for _, name := range names {
			found := false
			for _, w := range wordings {
				if w.Name == name {
					chosen, found = append(chosen, w), true
				}
			}
			if !found {
				fmt.Fprintf(os.Stderr, "error: '%s' names no wording; see workgraph approve %s --list\n", name, path)
				return 1
			}
		}
		wordings = chosen
	}
	waiting := workgraph.NotListed(kb, wordings)
	for _, w := range waiting {
		fmt.Printf("%s\n    %s\n", w.Name, strings.ReplaceAll(w.Text, "\n", "\n    "))
		for _, e := range w.Evidence {
			fmt.Println("  from", e)
		}
		fmt.Println()
	}
	fmt.Printf("%s not approved\n", count(len(waiting), "wording"))
	if *list || len(waiting) == 0 {
		return 0
	}
	if !stdinIsTerminal() {
		fmt.Fprintln(os.Stderr, "error: a person must approve this in a terminal")
		return 1
	}
	fmt.Print("Is every word above true, and yours to send? Type yes to approve: ")
	answer, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	if strings.TrimSpace(answer) != "yes" {
		fmt.Println("nothing approved")
		return 1
	}
	if err := workgraph.Approve(path, waiting); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		return 1
	}
	fmt.Printf("approved %s\n", count(len(waiting), "wording"))
	return 0
}

func nilIfEmptyStr(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func sha(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

func cmdATS(args []string) int {
	fs := flag.NewFlagSet("ats", flag.ContinueOnError)
	jd := fs.String("jd", "", "job description text file")
	kbPath := fs.String("kb", "", "knowledge base (records dir or YAML) whose skills and aliases are the keyword vocabulary")
	kwPath := fs.String("keywords", "", "keywords YAML file (keywords: [...], aliases: {...})")
	name := fs.String("name", "", "candidate name expected at top (default: first non-empty line)")
	email := fs.String("email", "", "candidate email (default: first email found)")
	sections := fs.String("sections", "", "comma-separated section headings in expected order")
	top := fs.Int("top", 60, "max JD keywords to evaluate")
	maxPages := fs.Int("max-pages", 2, "page budget")
	asJSON := fs.Bool("json", false, "emit JSON instead of text")
	if err := fs.Parse(reorder(args)); err != nil {
		return 2
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: workgraph ats <resume.pdf> [--jd jd.txt] [--kb ...] [--keywords ...]")
		return 2
	}
	opts := workgraph.ATSOptions{Name: *name, Email: *email, Top: *top, MaxPages: *maxPages}
	if *sections != "" {
		for _, s := range strings.Split(*sections, ",") {
			if s = strings.TrimSpace(s); s != "" {
				opts.Sections = append(opts.Sections, s)
			}
		}
	}
	var err error
	if opts.JDText, err = readJD(*jd); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	var parts []*workgraph.Keywords
	if *kbPath != "" {
		kb, ok := loadValid(*kbPath, "", true)
		if !ok {
			return 1
		}
		parts = append(parts, workgraph.KeywordsFromKB(kb))
	}
	if *kwPath != "" {
		kw, err := workgraph.LoadKeywords(*kwPath)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 2
		}
		parts = append(parts, kw)
	}
	opts.Keywords = workgraph.MergeKeywords(parts...)
	rep, err := workgraph.CheckATS(fs.Arg(0), opts)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		return 2
	}
	if *asJSON {
		os.Stdout.Write(workgraph.ATSReportJSON(rep))
	} else {
		fmt.Print(workgraph.FormatATS(rep, *jd))
	}
	if rep.Failed() {
		return 1
	}
	return 0
}
