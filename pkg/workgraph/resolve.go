package workgraph

import (
	"fmt"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// Bullet is one resolved bullet. Text is copied as written; Label is the
// optional bold prefix an exporter may print. BulletID is the bullet's full name,
// such as ACH-example#short, when it has an id.
type Bullet struct {
	AchievementID string `json:"achievement_id"`
	BulletID      string `json:"bullet_id,omitempty"`
	Text          string `json:"text"`
	TextSHA256    string `json:"text_sha256,omitempty"`
	Label         string `json:"label,omitempty"`
}

// ExperienceEntry is one printed role.
type ExperienceEntry struct {
	ID              string   `json:"id"`
	Company         string   `json:"company"`
	Position        string   `json:"position"`
	ProgressionNote string   `json:"progression_note,omitempty"`
	Team            string   `json:"team,omitempty"`
	Location        string   `json:"location,omitempty"`
	DateLabel       string   `json:"date_label,omitempty"`
	StartDate       string   `json:"start_date,omitempty"`
	EndDate         string   `json:"end_date,omitempty"`
	Summary         string   `json:"summary,omitempty"` // only set for the current role
	Current         bool     `json:"current"`
	Bullets         []Bullet `json:"bullets"`
}

// Role is one position at a company, decoded from a ROLE- record.
// Team is optional: the team, department, or practice area within the company.
type Role struct {
	ID              string     `yaml:"id" json:"id"`
	FormerIDs       []string   `yaml:"former_ids,omitempty" json:"former_ids,omitempty"`
	Title           string     `yaml:"title" json:"title"`
	AltTitles       []AltTitle `yaml:"alt_titles,omitempty" json:"alt_titles,omitempty"`
	Company         string     `yaml:"company" json:"company"`
	CompanyName     string     `yaml:"company_name,omitempty" json:"company_name,omitempty"`
	Team            string     `yaml:"team,omitempty" json:"team,omitempty"`
	StartDate       string     `yaml:"start_date" json:"start_date"`
	EndDate         string     `yaml:"end_date" json:"end_date"`
	DateLabel       string     `yaml:"date_label,omitempty" json:"date_label,omitempty"`
	Location        string     `yaml:"location,omitempty" json:"location,omitempty"`
	Summary         string     `yaml:"summary,omitempty" json:"summary,omitempty"`
	Kind            string     `yaml:"kind,omitempty" json:"kind,omitempty"`
	ParentRole      string     `yaml:"parent_role,omitempty" json:"parent_role,omitempty"`
	ProgressionNote string     `yaml:"progression_note,omitempty" json:"progression_note,omitempty"`
	ShowOn          []string   `yaml:"show_on,omitempty" json:"show_on,omitempty"`
	Hide            bool       `yaml:"hide,omitempty" json:"hide,omitempty"`
	SortOrder       *int       `yaml:"sort_order,omitempty" json:"sort_order,omitempty"`
}

// AltTitle is another phrasing of a role title, optionally tied to a resume focus.
type AltTitle struct {
	Title string `yaml:"title" json:"title"`
	Focus string `yaml:"focus,omitempty" json:"focus,omitempty"`
}

// Roles decodes the knowledge base's roles into Role structs, keyed by id.
func Roles(kb KB) (map[string]Role, error) {
	out := map[string]Role{}
	for id, rec := range kb.coll("roles") {
		raw, err := yaml.Marshal(rec)
		if err != nil {
			return nil, err
		}
		var role Role
		if err := yaml.Unmarshal(raw, &role); err != nil {
			return nil, fmt.Errorf("roles/%s: %w", id, err)
		}
		out[id] = role
	}
	return out, nil
}

// ProjectEntry is one printed project.
type ProjectEntry struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	StartDate string   `json:"start_date,omitempty"`
	EndDate   string   `json:"end_date,omitempty"`
	Bullets   []Bullet `json:"bullets"`
}

// SkillLine is one line of the Skills section.
type SkillLine struct {
	Label   string `json:"label"`
	Details string `json:"details"`
}

// EducationEntry is one printed education record.
type EducationEntry struct {
	ID          string `json:"id"`
	Institution string `json:"institution"`
	Area        string `json:"area,omitempty"`
	Degree      string `json:"degree"`
	EndDate     string `json:"end_date,omitempty"`
}

// LanguageEntry is one spoken language with its display proficiency.
type LanguageEntry struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Proficiency string `json:"proficiency"`
}

// Person is the resume header identity.
type Person struct {
	ID                string `json:"id"`
	Name              string `json:"name"`
	Email             string `json:"email"`
	Location          string `json:"location"`
	Website           string `json:"website,omitempty"`
	LinkedIn          string `json:"linkedin,omitempty"`
	GitHub            string `json:"github,omitempty"`
	WorkAuthorization string `json:"work_authorization,omitempty"`
}

// LeftOut records why a record was not used.
type LeftOut struct {
	ID     string `json:"id"`
	Reason string `json:"reason"`
}

// Texts holds the hashes of printed text that is not a bullet.
type Texts struct {
	Headline      string            `json:"headline,omitempty"`
	Summary       string            `json:"summary,omitempty"`
	RoleSummaries map[string]string `json:"role_summaries,omitempty"` // role id -> sha256
}

// Manifest lists the record ids a resume used and left out.
type Manifest struct {
	Resume           string              `json:"resume"`
	Focus            string              `json:"focus"`
	JDRanking        bool                `json:"jd_ranking"`
	Included         map[string][]string `json:"included"`
	Bullets          []map[string]any    `json:"bullets"`
	Texts            Texts               `json:"texts_sha256"`
	Wordings         []Wording           `json:"wordings,omitempty"`
	LeftOut          []LeftOut           `json:"left_out"`
	JDRankingByOwner map[string]any      `json:"jd_ranking_by_owner,omitempty"`
}

// ResolvedResume is the renderer-agnostic view of one resume.
type ResolvedResume struct {
	ResumeID             string            `json:"resume_id"`
	Name                 string            `json:"name,omitempty"`
	Focus                string            `json:"focus"`
	Person               Person            `json:"person"`
	Headline             string            `json:"headline"`
	Summary              string            `json:"summary,omitempty"`
	Skills               []SkillLine       `json:"skills"`
	Experience           []ExperienceEntry `json:"experience"`
	ProjectsSectionTitle string            `json:"projects_section_title"`
	Projects             []ProjectEntry    `json:"projects"`
	Certifications       []string          `json:"certifications"`
	Education            []EducationEntry  `json:"education"`
	Languages            []LanguageEntry   `json:"languages"`
	PageBudget           int               `json:"page_budget"`
	RenderOptions        map[string]any    `json:"render_options"`
	Manifest             Manifest          `json:"manifest"`
}

// RenderOption returns a top-level render option.
func (r *ResolvedResume) RenderOption(key string) (any, bool) {
	v, ok := r.RenderOptions[key]
	return v, ok
}

// RenderBool returns a boolean render option, or def.
func (r *ResolvedResume) RenderBool(key string, def bool) bool {
	if v, ok := r.RenderOptions[key]; ok {
		if b, ok := v.(bool); ok {
			return b
		}
	}
	return def
}

type resolver struct {
	kb         KB
	rid        string
	r          map[string]any
	focus      string
	skills     map[string]any
	jd         string
	hasJD      bool
	scorer     Scorer
	hiddenHere map[string]bool
	man        Manifest

	headline, summary map[string]any            // chosen options, or nil
	selected          map[string]selectedBullet // by achievement id; nil without a selection
	bullets           []Wording                 // printed so far
	errs              []error
}

type selectedBullet struct {
	order  int
	bullet map[string]any
}

func sortOrderOf(rec map[string]any) (int, bool) {
	switch v := rec["sort_order"].(type) {
	case int:
		return v, true
	case int64:
		return int(v), true
	case float64:
		return int(v), true
	case uint64:
		return int(v), true
	}
	return 0, false
}

type kv struct {
	id  string
	rec map[string]any
}

func orderLess(a, b kv) bool {
	sa, oka := sortOrderOf(a.rec)
	sb, okb := sortOrderOf(b.rec)
	if !oka {
		sa = 1 << 30
	}
	if !okb {
		sb = 1 << 30
	}
	if sa != sb {
		return sa < sb
	}
	return a.id < b.id
}

func itemsOf(m map[string]any) []kv {
	var out []kv
	for _, id := range sortedKeys(m) {
		out = append(out, kv{id, asMap(m[id])})
	}
	return out
}

func (rs *resolver) skillHidden(sid string) bool {
	return asBool(asMap(rs.skills[sid])["hide"]) || rs.hiddenHere[sid]
}

func (rs *resolver) useSkill(sid string) {
	if !rs.skillHidden(sid) && !containsStr(rs.man.Included["skills"], sid) {
		rs.man.Included["skills"] = append(rs.man.Included["skills"], sid)
	}
}

func (rs *resolver) leaveOut(id, reason string) {
	rs.man.LeftOut = append(rs.man.LeftOut, LeftOut{id, reason})
}

// listed returns the ids a resume lists under key. An absent key means "use the
// default" (false); an empty list means "none" (true).
func (rs *resolver) listed(key string) ([]string, bool) {
	_, ok := rs.r[key].([]any)
	return strList(rs.r[key]), ok
}

// keepListed narrows items to the listed ids, in list order, and records the rest as left out.
func (rs *resolver) keepListed(key string, items []kv) []kv {
	only, hasOnly := rs.listed(key)
	if !hasOnly {
		sort.SliceStable(items, func(i, j int) bool { return orderLess(items[i], items[j]) })
		return items
	}
	var kept []kv
	for _, it := range items {
		if containsStr(only, it.id) {
			kept = append(kept, it)
		} else {
			rs.leaveOut(it.id, "not in resume "+key+" list")
		}
	}
	sort.SliceStable(kept, func(i, j int) bool { return indexOf(only, kept[i].id) < indexOf(only, kept[j].id) })
	return kept
}

func (rs *resolver) pickBullet(a map[string]any) map[string]any {
	var usable []map[string]any
	for _, b := range asList(a["bullets"]) {
		bm := asMap(b)
		if bm != nil && !asBool(bm["hide"]) {
			usable = append(usable, bm)
		}
	}
	for _, b := range usable {
		if containsStr(strList(b["tags"]), rs.focus) {
			return b
		}
	}
	if len(usable) > 0 {
		return usable[0]
	}
	return nil
}

func (rs *resolver) explain(a map[string]any) (float64, map[string]any) {
	total := rs.scorer.Score(a, rs.r, rs.kb, rs.jd)
	if ex, ok := rs.scorer.(Explainer); ok {
		return total, ex.Explain(a, rs.r, rs.kb, rs.jd)
	}
	return total, map[string]any{"total": total}
}

type cand struct {
	id     string
	a      map[string]any
	b      map[string]any
	score  float64
	detail map[string]any
}

func (rs *resolver) selectAchievements(ownerKey, ownerID string, childRoles []string, cap *int) []Bullet {
	owners := map[string]bool{ownerID: true}
	for _, c := range childRoles {
		owners[c] = true
	}
	only, hasOnly := rs.listed("achievements")
	var cands []cand
	achs := rs.kb.coll("achievements")
	for _, aid := range sortedKeys(achs) {
		a := asMap(achs[aid])
		if a == nil || !owners[asStr(a[ownerKey])] {
			continue
		}
		var b map[string]any
		if rs.selected != nil {
			chosen, ok := rs.selected[aid]
			if !ok {
				rs.leaveOut(aid, "not in selection")
				continue
			}
			b = chosen.bullet
		} else if hasOnly && !containsStr(only, aid) {
			rs.leaveOut(aid, "not in resume achievements list")
			continue
		} else {
			b = rs.pickBullet(a)
		}
		if b == nil {
			rs.leaveOut(aid, "no bullet to print")
			continue
		}
		c := cand{id: aid, a: a, b: b}
		if rs.hasJD {
			c.score, c.detail = rs.explain(a)
		}
		cands = append(cands, c)
	}
	rankLess := func(i, j int) bool {
		if cands[i].score != cands[j].score {
			return cands[i].score > cands[j].score
		}
		return orderLess(kv{cands[i].id, cands[i].a}, kv{cands[j].id, cands[j].a})
	}
	if rs.hasJD {
		sort.SliceStable(cands, rankLess)
	} else {
		sort.SliceStable(cands, func(i, j int) bool {
			return orderLess(kv{cands[i].id, cands[i].a}, kv{cands[j].id, cands[j].a})
		})
	}
	if rs.selected != nil {
		sort.SliceStable(cands, func(i, j int) bool { return rs.selected[cands[i].id].order < rs.selected[cands[j].id].order })
		if cap != nil && len(cands) > *cap {
			rs.errs = append(rs.errs, fmt.Errorf("selection: %d bullets for %s, but max_bullets_per_role is %d", len(cands), ownerID, *cap))
		}
	} else if cap != nil && len(cands) > *cap {
		for _, c := range cands[*cap:] {
			rs.leaveOut(c.id, fmt.Sprintf("over max_bullets_per_role (%d)", *cap))
		}
		cands = cands[:*cap]
	}
	if rs.hasJD {
		ranked := append([]cand(nil), cands...)
		// ranking list covers all candidates, including those cut by the cap
		all := rs.candidatesForRanking(ownerKey, ownerID, childRoles)
		sort.SliceStable(all, func(i, j int) bool {
			if all[i].score != all[j].score {
				return all[i].score > all[j].score
			}
			return orderLess(kv{all[i].id, all[i].a}, kv{all[j].id, all[j].a})
		})
		var list []any
		for _, c := range all {
			list = append(list, map[string]any{"id": c.id, "score": c.detail})
		}
		if list == nil {
			list = []any{}
		}
		rs.man.JDRankingByOwner[ownerID] = list
		_ = ranked
		if rs.selected == nil {
			sort.SliceStable(cands, func(i, j int) bool {
				return orderLess(kv{cands[i].id, cands[i].a}, kv{cands[j].id, cands[j].a})
			})
		}
	}
	out := []Bullet{}
	for _, c := range cands {
		rs.man.Included["achievements"] = append(rs.man.Included["achievements"], c.id)
		bullet := Bullet{AchievementID: c.id, Text: strings.TrimSpace(asStr(c.b["text"])), Label: asStr(c.b["label"])}
		bullet.TextSHA256 = textHash(bullet.Text)
		entry := map[string]any{"id": c.id, "owner": asStr(c.a[ownerKey]), "label": c.b["label"], "text_sha256": bullet.TextSHA256}
		if id := asStr(c.b["id"]); id != "" {
			bullet.BulletID = c.id + "#" + id
			entry["bullet_id"] = bullet.BulletID
		}
		if rs.hasJD {
			entry["score"] = c.detail
		}
		rs.man.Bullets = append(rs.man.Bullets, entry)
		for _, sid := range strList(c.a["skills"]) {
			rs.useSkill(sid)
		}
		rs.bullets = append(rs.bullets, bulletWording(rs.kb, c.id, c.b))
		out = append(out, bullet)
	}
	return out
}

// candidatesForRanking repeats candidate gathering without recording left-outs.
func (rs *resolver) candidatesForRanking(ownerKey, ownerID string, childRoles []string) []cand {
	owners := map[string]bool{ownerID: true}
	for _, c := range childRoles {
		owners[c] = true
	}
	only, hasOnly := rs.listed("achievements")
	var cands []cand
	achs := rs.kb.coll("achievements")
	for _, aid := range sortedKeys(achs) {
		a := asMap(achs[aid])
		if a == nil || !owners[asStr(a[ownerKey])] {
			continue
		}
		if hasOnly && !containsStr(only, aid) {
			continue
		}
		b := rs.pickBullet(a)
		if b == nil {
			continue
		}
		c := cand{id: aid, a: a, b: b}
		c.score, c.detail = rs.explain(a)
		cands = append(cands, c)
	}
	return cands
}

func roleKind(r map[string]any) string {
	if k, ok := r["kind"].(string); ok && k != "" {
		return k
	}
	if _, present := r["kind"]; present && r["kind"] != nil {
		return asStr(r["kind"])
	}
	return "employment"
}

func (rs *resolver) roleShown(rid string, r map[string]any, only []string, hasOnly bool) bool {
	if hasOnly && !containsStr(only, rid) {
		rs.leaveOut(rid, "not in resume roles list")
		return false
	}
	if asBool(r["hide"]) {
		rs.leaveOut(rid, "hide: true")
		return false
	}
	return rs.roleAllowed(rid, r)
}

// roleAllowed applies the filters that also cover a child role's bullets.
func (rs *resolver) roleAllowed(rid string, r map[string]any) bool {
	if ex := strList(rs.r["exclude_role_kinds"]); containsStr(ex, roleKind(r)) {
		rs.leaveOut(rid, fmt.Sprintf("role kind '%s' is in exclude_role_kinds", roleKind(r)))
		return false
	}
	if so := strList(r["show_on"]); len(so) > 0 && !containsStr(so, rs.focus) {
		rs.leaveOut(rid, "show_on does not include this resume's focus")
		return false
	}
	return true
}

func intPtr(v any) *int {
	switch t := v.(type) {
	case int:
		return &t
	case int64:
		i := int(t)
		return &i
	case float64:
		i := int(t)
		return &i
	}
	return nil
}

func (rs *resolver) experience() []ExperienceEntry {
	roles := rs.kb.coll("roles")
	companies := rs.kb.coll("companies")
	only, hasOnly := rs.listed("roles")
	shown := map[string]map[string]any{}
	for _, rid := range sortedKeys(roles) {
		r := asMap(roles[rid])
		if asStr(r["parent_role"]) == "" && rs.roleShown(rid, r, only, hasOnly) {
			shown[rid] = r
		}
	}
	var tops []kv
	children := map[string][]string{}
	for _, rid := range sortedKeys(roles) {
		r := asMap(roles[rid])
		if pr := asStr(r["parent_role"]); pr != "" && rs.roleAllowed(rid, r) {
			children[pr] = append(children[pr], rid)
		}
	}
	for _, rid := range sortedKeys2(shown) {
		tops = append(tops, kv{rid, shown[rid]})
	}
	if hasOnly {
		sort.SliceStable(tops, func(i, j int) bool { return indexOf(only, tops[i].id) < indexOf(only, tops[j].id) })
	} else {
		sort.SliceStable(tops, func(i, j int) bool {
			si, oki := sortOrderOf(tops[i].rec)
			sj, okj := sortOrderOf(tops[j].rec)
			if !oki {
				si = 1 << 30
			}
			if !okj {
				sj = 1 << 30
			}
			if si != sj {
				return si < sj
			}
			di, dj := asStr(tops[i].rec["start_date"]), asStr(tops[j].rec["start_date"])
			if di != dj {
				return di > dj
			}
			return tops[i].id < tops[j].id
		})
	}
	current := ""
	for _, t := range tops {
		if asStr(t.rec["end_date"]) == "present" && roleKind(t.rec) == "employment" {
			current = t.id
			break
		}
	}
	cap := intPtr(rs.r["max_bullets_per_role"])
	entries := []ExperienceEntry{}
	for _, t := range tops {
		rid, r := t.id, t.rec
		isCurrent := rid == current
		title := asStr(r["title"])
		for _, alt := range asList(r["alt_titles"]) {
			if am := asMap(alt); am != nil && asStr(am["focus"]) == rs.focus && am["focus"] != nil {
				title = asStr(am["title"])
			}
		}
		companyID := asStr(r["company"])
		company := asStr(r["company_name"])
		if company == "" {
			company = asStr(asMap(companies[companyID])["name"])
		}
		e := ExperienceEntry{ID: rid, Company: company, Position: title, ProgressionNote: asStr(r["progression_note"]),
			Team:     asStr(r["team"]),
			Location: asStr(r["location"]), Current: isCurrent, DateLabel: asStr(r["date_label"])}
		if e.DateLabel == "" {
			e.StartDate = asStr(r["start_date"])
			e.EndDate = asStr(r["end_date"])
		}
		if s := asStr(r["summary"]); s != "" && isCurrent {
			e.Summary = s
		}
		e.Bullets = rs.selectAchievements("role", rid, children[rid], cap)
		entries = append(entries, e)
		rs.man.Included["roles"] = append(rs.man.Included["roles"], rid)
		for _, c := range children[rid] {
			for _, b := range rs.man.Bullets {
				if b["owner"] == c {
					rs.man.Included["roles"] = append(rs.man.Included["roles"], c)
					break
				}
			}
		}
		if !containsStr(rs.man.Included["companies"], companyID) {
			rs.man.Included["companies"] = append(rs.man.Included["companies"], companyID)
		}
	}
	for _, pr := range sortedKeys2(children) {
		for _, c := range children[pr] {
			if shown[pr] == nil {
				rs.leaveOut(c, fmt.Sprintf("parent role '%s' is not shown", pr))
			} else if !containsStr(rs.man.Included["roles"], c) {
				rs.leaveOut(c, fmt.Sprintf("no bullets to print under parent role '%s'", pr))
			}
		}
	}
	return entries
}

// leaveOutUnowned records achievements never considered because their role or project is not shown.
func (rs *resolver) leaveOutUnowned() {
	done := map[string]bool{}
	for _, id := range rs.man.Included["achievements"] {
		done[id] = true
	}
	for _, l := range rs.man.LeftOut {
		done[l.ID] = true
	}
	for _, it := range itemsOf(rs.kb.coll("achievements")) {
		if done[it.id] {
			continue
		}
		owner := "role"
		if asStr(it.rec[owner]) == "" {
			owner = "project"
		}
		rs.leaveOut(it.id, fmt.Sprintf("%s '%s' is not shown", owner, asStr(it.rec[owner])))
	}
}

func indexOf(l []string, s string) int {
	for i, x := range l {
		if x == s {
			return i
		}
	}
	return len(l)
}

func (rs *resolver) projects() []ProjectEntry {
	items := rs.keepListed("projects", itemsOf(rs.kb.coll("projects")))
	out := []ProjectEntry{}
	for _, it := range items {
		p := it.rec
		if asBool(p["hide"]) {
			rs.leaveOut(it.id, "hide: true")
			continue
		}
		e := ProjectEntry{ID: it.id, Name: asStr(p["name"])}
		if sd := asStr(p["start_date"]); sd != "" {
			e.StartDate = sd
			e.EndDate = asStr(p["end_date"])
		}
		e.Bullets = rs.selectAchievements("project", it.id, nil, nil)
		out = append(out, e)
		rs.man.Included["projects"] = append(rs.man.Included["projects"], it.id)
		for _, sid := range strList(p["skills"]) {
			rs.useSkill(sid)
		}
	}
	return out
}

func (rs *resolver) skillsSection() []SkillLine {
	out := []SkillLine{}
	if lines, ok := rs.r["skills"].([]any); ok {
		for _, l := range lines {
			lm := asMap(l)
			out = append(out, SkillLine{Label: asStr(lm["label"]), Details: asStr(lm["details"])})
		}
		return out
	}
	groups := map[string][]kv{}
	labels := map[string]string{}
	for _, sid := range sortedKeys(rs.skills) {
		s := asMap(rs.skills[sid])
		g := asStr(s["skills_group"])
		if rs.skillHidden(sid) || g == "" {
			continue
		}
		groups[g] = append(groups[g], kv{sid, s})
		lbl := asStr(s["skills_label"])
		if lbl == "" {
			lbl = asStr(s["name"])
		}
		labels[sid] = lbl
	}
	order := strList(rs.r["skills_group_order"])
	names := sortedKeys2(groups)
	sort.SliceStable(names, func(i, j int) bool {
		ii, jj := indexOf(order, names[i]), indexOf(order, names[j])
		if ii != jj {
			return ii < jj
		}
		return names[i] < names[j]
	})
	for _, g := range names {
		items := groups[g]
		sort.SliceStable(items, func(i, j int) bool { return orderLess(items[i], items[j]) })
		var parts []string
		for _, it := range items {
			rs.useSkill(it.id)
			parts = append(parts, labels[it.id])
		}
		out = append(out, SkillLine{Label: g, Details: strings.Join(parts, ", ")})
	}
	return out
}

func sortedKeys2[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

var months = []string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"}

func monthYear(pd string) string {
	if pd == "" {
		return ""
	}
	if len(pd) == 7 && pd[4] == '-' {
		var m int
		fmt.Sscanf(pd[5:], "%d", &m)
		if m >= 1 && m <= 12 && isDigits(pd[:4]) && isDigits(pd[5:]) {
			return months[m-1] + " " + pd[:4]
		}
	}
	return pd
}

func isDigits(s string) bool {
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return len(s) > 0
}

func (rs *resolver) certifications() []string {
	items := rs.keepListed("certifications", itemsOf(rs.kb.coll("certifications")))
	excluded := strList(rs.r["exclude_cert_statuses"])
	out := []string{}
	for _, it := range items {
		c := it.rec
		if st := asStr(c["status"]); st != "" && containsStr(excluded, st) {
			rs.leaveOut(it.id, fmt.Sprintf("status '%s' is in exclude_cert_statuses", st))
			continue
		}
		var text string
		if dt := asStr(c["display_text"]); dt != "" {
			text = dt
		} else {
			text = asStr(c["name"]) + ", " + asStr(c["issuer"])
			if my := monthYear(asStr(c["issued_date"])); my != "" {
				text += " (" + my + ")"
			}
		}
		out = append(out, text)
		rs.man.Included["certifications"] = append(rs.man.Included["certifications"], it.id)
	}
	return out
}

func (rs *resolver) education() []EducationEntry {
	items := rs.keepListed("education", itemsOf(rs.kb.coll("education")))
	out := []EducationEntry{}
	for _, it := range items {
		e := it.rec
		out = append(out, EducationEntry{ID: it.id, Institution: asStr(e["institution"]), Area: asStr(e["area"]),
			Degree: asStr(e["degree"]), EndDate: asStr(e["end_date"])})
		rs.man.Included["education"] = append(rs.man.Included["education"], it.id)
	}
	return out
}

func titleCaseProf(value string) string {
	fields := strings.FieldsFunc(strings.TrimSpace(value), func(r rune) bool { return r == '_' || r == ' ' || r == '\t' || r == '\n' })
	for i, w := range fields {
		rs := []rune(w)
		fields[i] = strings.ToUpper(string(rs[0])) + string(rs[1:])
	}
	return strings.Join(fields, " ")
}

func (rs *resolver) languages() []LanguageEntry {
	items := itemsOf(rs.kb.coll("languages"))
	sort.SliceStable(items, func(i, j int) bool { return orderLess(items[i], items[j]) })
	out := []LanguageEntry{}
	for _, it := range items {
		rs.man.Included["languages"] = append(rs.man.Included["languages"], it.id)
		prof := asStr(it.rec["proficiency"])
		lbl := TaxonomyLabel(rs.kb, "language_proficiencies", prof)
		if lbl == "" {
			lbl = titleCaseProf(prof)
		}
		out = append(out, LanguageEntry{ID: it.id, Name: asStr(it.rec["name"]), Proficiency: lbl})
	}
	return out
}

func textsOf(r *ResolvedResume) Texts {
	t := Texts{RoleSummaries: map[string]string{}}
	if r.Headline != "" {
		t.Headline = textHash(r.Headline)
	}
	if r.Summary != "" {
		t.Summary = textHash(r.Summary)
	}
	for _, e := range r.Experience {
		if e.Summary != "" {
			t.RoleSummaries[e.ID] = textHash(e.Summary)
		}
	}
	return t
}

// Resolve picks and orders the records for one resume. jdText is optional; when
// given, achievements are ranked by scorer (nil means DefaultScorer).
func Resolve(kb KB, resumeID string, jdText string, scorer Scorer) (*ResolvedResume, error) {
	return ResolveSelected(kb, resumeID, jdText, scorer, nil)
}

// ResolveSelected is Resolve with the wordings that sel chooses (nil for the defaults).
func ResolveSelected(kb KB, resumeID string, jdText string, scorer Scorer, sel *Selection) (*ResolvedResume, error) {
	resumes := kb.coll("resumes")
	r := asMap(resumes[resumeID])
	if r == nil {
		return nil, fmt.Errorf("resume '%s' not found%s; available: %s", resumeID, idHint(kb.formerIDs(kb.Collections(nil)), resumeID, sortedKeys(resumes)), strings.Join(sortedKeys(resumes), ", "))
	}
	if scorer == nil {
		scorer = NewDefaultScorer()
	}
	rs := &resolver{kb: kb, rid: resumeID, r: r, focus: asStr(r["focus"]), skills: kb.coll("skills"),
		jd: strings.ToLower(jdText), hasJD: jdText != "", scorer: scorer, hiddenHere: map[string]bool{}}
	for _, s := range strList(r["hide_skills"]) {
		rs.hiddenHere[s] = true
	}
	if err := rs.applySelection(sel); err != nil {
		return nil, err
	}
	rs.man = Manifest{Resume: resumeID, Focus: rs.focus, JDRanking: rs.hasJD, Bullets: []map[string]any{}, LeftOut: []LeftOut{},
		Included: map[string][]string{}}
	for _, k := range []string{"persons", "companies", "roles", "achievements", "projects", "skills", "certifications", "education", "languages"} {
		rs.man.Included[k] = []string{}
	}
	if rs.hasJD {
		rs.man.JDRankingByOwner = map[string]any{}
	}
	person := asMap(kb["person"])
	rs.man.Included["persons"] = append(rs.man.Included["persons"], asStr(person["id"]))

	out := &ResolvedResume{
		ResumeID: resumeID, Name: asStr(r["name"]), Focus: rs.focus,
		Person: Person{ID: asStr(person["id"]), Name: asStr(person["name"]), Email: asStr(person["email"]),
			Location: asStr(person["location"]), Website: asStr(person["website"]), LinkedIn: asStr(person["linkedin"]),
			GitHub: asStr(person["github"])},
		Headline:             asStr(r["headline"]),
		ProjectsSectionTitle: "Selected Projects",
		PageBudget:           2,
		RenderOptions:        map[string]any{},
	}
	if t := asStr(r["projects_section_title"]); t != "" {
		out.ProjectsSectionTitle = t
	}
	if pb := intPtr(r["page_budget"]); pb != nil {
		out.PageBudget = *pb
	}
	if inc, ok := r["include_summary"].(bool); (!ok || inc) && strings.TrimSpace(asStr(r["summary"])) != "" {
		out.Summary = strings.TrimSpace(asStr(r["summary"]))
	}
	if rs.headline != nil {
		out.Headline = strings.TrimSpace(asStr(rs.headline["text"]))
	}
	if rs.summary != nil {
		out.Summary = strings.TrimSpace(asStr(rs.summary["text"]))
	}
	if ro := asMap(r["render_options"]); ro != nil {
		out.RenderOptions = ro
	}
	if out.RenderBool("show_work_authorization", false) {
		out.Person.WorkAuthorization = asStr(person["work_authorization"])
	}
	out.Skills = rs.skillsSection()
	out.Experience = rs.experience()
	out.Projects = rs.projects()
	rs.leaveOutUnowned()
	if err := rs.checkSelected(); err != nil {
		return nil, err
	}
	rs.man.Texts = textsOf(out)
	rs.man.Wordings = rs.printedWordings(out)
	out.Certifications = rs.certifications()
	out.Education = rs.education()
	out.Languages = rs.languages()

	// finalize manifest like the old compiler: sort included sets, sort left_out
	for k, v := range rs.man.Included {
		if k == "achievements" {
			continue
		}
		seen := map[string]bool{}
		var u []string
		for _, x := range v {
			if !seen[x] {
				seen[x] = true
				u = append(u, x)
			}
		}
		sort.Strings(u)
		if u == nil {
			u = []string{}
		}
		rs.man.Included[k] = u
	}
	sort.SliceStable(rs.man.LeftOut, func(i, j int) bool {
		if rs.man.LeftOut[i].ID != rs.man.LeftOut[j].ID {
			return rs.man.LeftOut[i].ID < rs.man.LeftOut[j].ID
		}
		return rs.man.LeftOut[i].Reason < rs.man.LeftOut[j].Reason
	})
	out.Manifest = rs.man
	return out, nil
}
