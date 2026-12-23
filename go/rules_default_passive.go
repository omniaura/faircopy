package faircopy

import (
	"fmt"
	"regexp"
	"strings"
)

// --- 10. no-passive-voice (rules-default) -----------------------------------

// NoPassiveVoiceDefaultOptions configures @faircopy/rules-default's no-passive-voice rule.
type NoPassiveVoiceDefaultOptions struct {
	Auxiliaries    []string
	Participles    []string
	AllowedPhrases []string
}

var defaultPassiveAuxiliaries = []string{"is", "are", "was", "were", "be", "been", "being"}

var defaultPassiveParticiples = []string{
	"accepted", "accomplished", "achieved", "acquired", "added", "addressed", "adjusted", "admired",
	"admitted", "adopted", "advanced", "affected", "afforded", "agreed", "allowed", "announced",
	"answered", "anticipated", "approved", "arranged", "asked", "assembled", "assessed", "assigned",
	"assisted", "assumed", "assured", "attached", "attacked", "attempted", "attended", "attracted",
	"avoided", "awarded", "based", "beaten", "become", "begun", "believed", "belonged", "benefited",
	"betrayed", "blamed", "blessed", "blocked", "blown", "boarded", "boiled", "booked", "borrowed",
	"bothered", "bought", "bound", "branded", "broken", "brought", "built", "burned", "burst",
	"called", "captured", "carried", "caused", "caught", "celebrated", "challenged", "changed",
	"charged", "chased", "checked", "chosen", "claimed", "cleaned", "cleared", "clicked", "climbed",
	"closed", "coached", "collected", "combined", "come", "comforted", "committed", "communicated",
	"compared", "competed", "completed", "complicated", "composed", "computed", "conceived",
	"concentrated", "concerned", "concluded", "conditioned", "conducted", "confirmed", "connected",
	"considered", "consisted", "constructed", "consulted", "consumed", "contacted", "contained",
	"continued", "contributed", "controlled", "converted", "convinced", "cooked", "cost", "counted",
	"covered", "created", "crossed", "crowded", "crushed", "cried", "cut", "damaged", "danced",
	"dated", "dealt", "decided", "declared", "declined", "decorated", "decreased", "defeated",
	"defended", "defined", "delayed", "delivered", "demanded", "demonstrated", "denied", "departed",
	"depended", "described", "deserved", "designed", "destroyed", "detailed", "detected", "determined",
	"developed", "devoted", "differed", "digested", "diminished", "directed", "discovered", "discussed",
	"displayed", "distributed", "disturbed", "divided", "done", "doubled", "doubted", "drafted",
	"dragged", "drawn", "dressed", "driven", "dropped", "drowned", "dug", "earned", "eaten",
	"edited", "educated", "elected", "eliminated", "embarrassed", "emerged", "employed", "enabled",
	"encouraged", "ended", "engaged", "engineered", "enjoyed", "entered", "entertained", "equipped",
	"escaped", "established", "estimated", "evaluated", "evolved", "examined", "exceeded", "exchanged",
	"excited", "excused", "executed", "exercised", "exhausted", "exhibited", "expanded", "expected",
	"experienced", "explained", "exploded", "explored", "exported", "exposed", "expressed", "extended",
	"faced", "failed", "fallen", "favored", "feared", "featured", "fed", "felt", "fetched",
	"fielded", "filled", "filmed", "filtered", "financed", "finished", "fired", "fitted", "fixed",
	"flashed", "flown", "focused", "folded", "followed", "forced", "forgotten", "formed", "founded",
	"framed", "freed", "frozen", "frustrated", "fueled", "fulfilled", "functioned", "funded",
	"gained", "gathered", "given", "gone", "governed", "grabbed", "graded", "granted", "greeted",
	"grown", "guaranteed", "guarded", "guessed", "guided", "handled", "hanged", "happened", "harmed",
	"harvested", "hated", "headed", "healed", "heard", "heated", "helped", "hidden", "highlighted",
	"hired", "hit", "held", "honored", "hooked", "hoped", "hosted", "hunted", "hurried", "hurt",
	"identified", "ignored", "illustrated", "imagined", "implemented", "implied", "imported",
	"imposed", "impressed", "improved", "included", "increased", "indicated", "influenced", "informed",
	"initiated", "injured", "inquired", "inserted", "inspected", "inspired", "installed", "instructed",
	"intended", "interacted", "interested", "interrupted", "interviewed", "introduced", "invented",
	"invested", "investigated", "invited", "involved", "isolated", "issued", "joined", "judged",
	"jumped", "justified", "kept", "kicked", "killed", "kissed", "knocked", "known", "labeled",
	"lacked", "landed", "lasted", "launched", "learned", "leased", "left", "lent", "let", "licensed",
	"lifted", "lighted", "liked", "limited", "linked", "listed", "listened", "lived", "loaded",
	"located", "locked", "logged", "looked", "lost", "loved", "made", "maintained", "managed",
	"manufactured", "marked", "marketed", "married", "mastered", "matched", "mattered", "matured",
	"meant", "measured", "met", "mentioned", "merged", "messed", "migrated", "minded", "missed",
	"mixed", "modified", "monitored", "moved", "multiplied", "named", "narrowed", "needed",
	"negotiated", "noted", "noticed", "obtained", "occurred", "offered", "opened", "operated",
	"opposed", "ordered", "organized", "oriented", "originated", "overcome", "overlooked", "owned",
	"paced", "packed", "paid", "painted", "paired", "parked", "participated", "passed", "patented",
	"paused", "perceived", "performed", "permitted", "persuaded", "phased", "picked", "pictured",
	"placed", "planned", "planted", "played", "pleased", "plugged", "pointed", "polished", "popped",
	"possessed", "posted", "poured", "powered", "praised", "prayed", "preached", "preceded",
	"predicted", "preferred", "prepared", "prescribed", "presented", "preserved", "pressed", "pretended",
	"prevented", "priced", "printed", "prioritized", "processed", "produced", "profited", "programmed",
	"prohibited", "promised", "promoted", "prompted", "proposed", "protected", "proved", "provided",
	"published", "pulled", "pumped", "punched", "purchased", "pursued", "pushed", "put", "qualified",
	"questioned", "quit", "quoted", "raised", "ranked", "rated", "reached", "reacted", "read",
	"realized", "received", "recognized", "recommended", "reconciled", "recorded", "recovered",
	"recruited", "reduced", "referred", "reflected", "refused", "regarded", "regulated", "rejected",
	"related", "released", "remained", "remembered", "reminded", "removed", "rendered", "renewed",
	"rented", "repaired", "repeated", "replaced", "replied", "reported", "represented", "reproduced",
	"requested", "required", "researched", "reserved", "resolved", "respected", "responded", "restored",
	"resulted", "retained", "retired", "retrieved", "returned", "revealed", "reviewed", "revised",
	"revived", "rewarded", "ridden", "risen", "rolled", "rooted", "rounded", "ruled", "run", "rushed",
	"sacrificed", "said", "sold", "sampled", "saved", "scanned", "scared", "scheduled", "scored",
	"scraped", "scratched", "screened", "searched", "seasoned", "seated", "secured", "seen", "selected",
	"sent", "separated", "served", "serviced", "set", "settled", "settled", "shaped", "shared",
	"shocked", "shaken", "shaped", "shipped", "shocked", "shot", "shown", "shut", "signed", "simplified",
	"singled", "sited", "situated", "sized", "sketched", "skilled", "slammed", "slashed", "slid",
	"slipped", "slowed", "smashed", "smelled", "smiled", "smoked", "snapped", "soaked", "sold",
	"solved", "sorted", "sought", "sounded", "spared", "sparked", "spawned", "spearheaded", "specified",
	"spent", "spilled", "spun", "split", "spoken", "sponsored", "spotted", "spread", "sprung",
	"staged", "stained", "staked", "stalled", "stamped", "started", "stated", "stationed", "stayed",
	"stolen", "stepped", "sticked", "stimulated", "stirred", "stopped", "stored", "strained",
	"streamed", "strengthened", "stressed", "stretched", "stricken", "struck", "structured",
	"struggled", "studied", "stuffed", "styled", "submitted", "substituted", "succeeded", "sucked",
	"sued", "suffered", "suggested", "suited", "summed", "supplied", "supported", "supposed",
	"surprised", "surrounded", "surveyed", "survived", "suspected", "suspended", "sustained", "swallowed",
	"swapped", "swept", "swelled", "swung", "switched", "tackled", "tagged", "taken", "talked",
	"tapped", "targeted", "tasted", "taught", "torn", "tested", "testified", "texted", "thanked",
	"thrown", "thrust", "ticked", "tied", "tightened", "timed", "tipped", "tired", "titled",
	"tolerated", "topped", "touched", "toured", "tracked", "traded", "trained", "transferred",
	"transformed", "translated", "transmitted", "transported", "trapped", "traveled", "treated",
	"trimmed", "tripled", "triumphed", "troubled", "trusted", "tried", "turned", "twisted", "typed",
	"undergone", "understood", "undertaken", "unfolded", "unified", "united", "updated", "upgraded",
	"upheld", "upset", "used", "utilized", "valued", "vanished", "varied", "verified", "vetoed",
	"viewed", "visited", "voiced", "voted", "waged", "waited", "walked", "wandered", "wanted",
	"warned", "warranted", "washed", "wasted", "watched", "weakened", "worn", "welcomed", "won",
	"wondered", "worked", "worried", "worshiped", "wounded", "written", "wrung", "yielded",
}

const passiveDefaultHelp = "Passive voice often hides the actor and adds drag. " +
	"Prefer naming who did the action unless the actor genuinely does not matter."

// phraseStarters between a verb and a participle say the two don't belong
// together, as in "is a team based in Oslo" and "are in the shared folder".
var phraseStarters = map[string]bool{
	"a": true, "an": true, "the": true, "this": true, "that": true, "these": true, "those": true, "my": true, "your": true, "his": true, "her": true, "its": true, "our": true, "their": true,
	"about": true, "as": true, "at": true, "by": true, "for": true, "from": true, "in": true, "into": true, "of": true, "on": true, "over": true, "to": true, "under": true, "with": true,
	"and": true, "but": true, "if": true, "or": true, "so": true, "than": true, "because": true, "while": true,
	"how": true, "what": true, "when": true, "where": true, "which": true, "who": true, "whose": true, "why": true,
}

// passiveMatcher finds an auxiliary, up to three words and a participle. Go's
// regexps have no lookahead, so it reads the words between by hand.
type passiveMatcher struct {
	auxiliary  *regexp.Regexp
	participle *regexp.Regexp // anchored to the start
}

var passiveGapWord = regexp.MustCompile(`^(\w+)` + sp + `+`)

func newPassiveMatcher(auxiliaries, participles []string) passiveMatcher {
	alternatives := func(words []string) string {
		escaped := make([]string, len(words))
		for i, w := range words {
			escaped[i] = escapeRegexLiteral(w)
		}
		return strings.Join(escaped, "|")
	}
	return passiveMatcher{
		auxiliary:  regexp.MustCompile(foldASCII(`\b(?:` + alternatives(auxiliaries) + `)` + sp + `+`)),
		participle: regexp.MustCompile(foldASCII(`^(?:` + alternatives(participles) + `)\b`)),
	}
}

// end returns where the participle that follows an auxiliary ends, or -1. It
// prefers the furthest one within reach.
func (m passiveMatcher) end(text string) int {
	starts := []int{0}
	for len(starts) <= 3 {
		at := starts[len(starts)-1]
		word := passiveGapWord.FindStringSubmatchIndex(text[at:])
		if word == nil || phraseStarters[jsLower(text[at:at+word[3]])] {
			break
		}
		starts = append(starts, at+word[1])
	}
	for i := len(starts) - 1; i >= 0; i-- {
		loc := m.participle.FindStringIndex(text[starts[i]:])
		if loc == nil {
			continue
		}
		// A hyphen after the participle makes an adjective: "is read-only".
		if end := starts[i] + loc[1]; end == len(text) || text[end] != '-' {
			return end
		}
	}
	return -1
}

// findAll returns the UTF-16 range of each passive construction.
func (m passiveMatcher) findAll(t *jsText) [][2]int {
	var out [][2]int
	done := 0
	for _, aux := range m.auxiliary.FindAllStringIndex(t.units, -1) {
		if aux[0] < done {
			continue
		}
		if end := m.end(t.units[aux[1]:]); end >= 0 {
			done = aux[1] + end
			out = append(out, [2]int{t.unitOfUnitsByte(aux[0]), t.unitOfUnitsByte(done)})
		}
	}
	return out
}

var defaultPassiveMatcher = newPassiveMatcher(defaultPassiveAuxiliaries, defaultPassiveParticiples)

type noPassiveVoiceDefaultRule struct{}

func (noPassiveVoiceDefaultRule) ID() string { return "no-passive-voice" }
func (noPassiveVoiceDefaultRule) Description() string {
	return "Flag likely passive-voice constructions using auxiliary + past participle patterns"
}
func (noPassiveVoiceDefaultRule) Help() string { return passiveDefaultHelp }
func (noPassiveVoiceDefaultRule) Check(in RuleInput) []Finding {
	aux := defaultPassiveAuxiliaries
	parts := defaultPassiveParticiples
	var allowed []string
	custom := false
	switch o := in.Options.(type) {
	case NoPassiveVoiceDefaultOptions:
		if len(o.Auxiliaries) > 0 {
			aux = o.Auxiliaries
			custom = true
		}
		if len(o.Participles) > 0 {
			parts = o.Participles
			custom = true
		}
		allowed = o.AllowedPhrases
	case *NoPassiveVoiceDefaultOptions:
		if o != nil {
			if len(o.Auxiliaries) > 0 {
				aux = o.Auxiliaries
				custom = true
			}
			if len(o.Participles) > 0 {
				parts = o.Participles
				custom = true
			}
			allowed = o.AllowedPhrases
		}
	case map[string]any:
		if a, ok := optStringSlice(o, "auxiliaries"); ok && len(a) > 0 {
			aux = a
			custom = true
		}
		if p, ok := optStringSlice(o, "participles"); ok && len(p) > 0 {
			parts = p
			custom = true
		}
		if al, ok := optStringSlice(o, "allowedPhrases"); ok {
			allowed = al
		}
	}
	matcher := defaultPassiveMatcher
	if custom {
		matcher = newPassiveMatcher(aux, parts)
	}
	lowerAllowed := make([]string, len(allowed))
	for i, p := range allowed {
		lowerAllowed[i] = jsLower(p)
	}
	t := newJSText(in.Text)
	var out []Finding
	for _, m := range matcher.findAll(t) {
		matched := t.sliceUnits(m[0], m[1])
		lm := jsLower(matched)
		skip := false
		for _, a := range lowerAllowed {
			if strings.Contains(lm, a) {
				skip = true
				break
			}
		}
		if skip {
			continue
		}
		start, end, ok := in.mapRange(m[0], m[1])
		if !ok {
			continue
		}
		out = append(out, Finding{
			RuleID:   "no-passive-voice",
			Severity: "warn",
			Message:  fmt.Sprintf(`rewrite passive construction "%s" with a named actor`, matched),
			Help:     passiveDefaultHelp,
			Start:    start,
			End:      end,
		})
	}
	return out
}
