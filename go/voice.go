package faircopy

import (
	"encoding/json"
	"errors"
	"regexp"
	"strings"
)

// Profile is a runnable chat/review profile (built-in preset or custom voice profile).
type Profile struct {
	id      string
	context string
	inner   *profile
}

// ID returns the profile identifier (e.g. "general-v1" or a custom voice profile ID).
func (p *Profile) ID() string { return p.id }

// Context returns the writing context ("general", "chat", "email", or "").
func (p *Profile) Context() string { return p.context }

// RuleSetting configures a rule inside CreatePresetProfile.
type RuleSetting struct {
	Severity string
	Allow    []string
	Phrases  []string
}

var reVoiceProfileID = regexp.MustCompile(`^[a-z][a-z0-9-]{0,63}$`)

// ParseVoiceProfile parses a data-only personal voice profile JSON document,
// matching @faircopy/chat/server's parseVoiceProfile validation rules exactly.
func ParseVoiceProfile(raw []byte) (*Profile, error) {
	var top map[string]json.RawMessage
	if err := json.Unmarshal(raw, &top); err != nil || top == nil {
		return nil, errors.New("Invalid voice profile")
	}
	for k := range top {
		if k != "version" && k != "id" && k != "rules" {
			return nil, errors.New("Invalid voice profile")
		}
	}
	if !isNumberOne(top["version"]) {
		return nil, errors.New("Invalid voice profile")
	}
	id, ok := jsonString(top["id"])
	if !ok || !reVoiceProfileID.MatchString(id) || presetProfiles[id] != nil {
		return nil, errors.New("Invalid voice profile")
	}
	var rulesRaw map[string]json.RawMessage
	if err := json.Unmarshal(top["rules"], &rulesRaw); err != nil || rulesRaw == nil {
		return nil, errors.New("Invalid voice profile")
	}
	overrides := make(map[string]RuleSetting, len(rulesRaw))
	phraseCount := 0
	for ruleID, cfgRaw := range rulesRaw {
		var sev string
		var optsRaw map[string]json.RawMessage
		if s, ok := jsonString(cfgRaw); ok {
			sev = s
		} else {
			var tuple []json.RawMessage
			if err := json.Unmarshal(cfgRaw, &tuple); err != nil || len(tuple) != 2 {
				return nil, errors.New("Invalid voice rule")
			}
			s, ok := jsonString(tuple[0])
			if !ok {
				return nil, errors.New("Invalid voice rule")
			}
			sev = s
			if err := json.Unmarshal(tuple[1], &optsRaw); err != nil || optsRaw == nil {
				return nil, errors.New("Invalid voice rule")
			}
		}
		if sev != "off" && sev != "warn" && sev != "error" {
			return nil, errors.New("Invalid voice rule")
		}
		setting := RuleSetting{Severity: sev}
		for k, val := range optsRaw {
			if ruleID == "no-em-dash" || (k != "allow" && k != "phrases") {
				return nil, errors.New("Invalid voice phrase")
			}
			var list []json.RawMessage
			if err := json.Unmarshal(val, &list); err != nil || list == nil {
				return nil, errors.New("Invalid voice phrase")
			}
			parsed := make([]string, 0, len(list))
			for _, item := range list {
				phrase, ok := jsonString(item)
				if !ok || strings.TrimFunc(phrase, isJSSpace) == "" || utf16Len(phrase) > 128 {
					return nil, errors.New("Invalid voice phrase")
				}
				parsed = append(parsed, phrase)
			}
			phraseCount += len(parsed)
			if k == "allow" {
				setting.Allow = parsed
			} else {
				setting.Phrases = parsed
			}
		}
		overrides[ruleID] = setting
	}
	if phraseCount > 64 {
		return nil, errors.New("Too many voice phrases")
	}
	pr, err := CreatePresetProfile(ChatProfileID, overrides)
	if err != nil {
		return nil, err
	}
	pr.id = id
	pr.context = "chat"
	pr.inner.id = id
	pr.inner.context = "chat"
	return pr, nil
}

// CreatePresetProfile builds a runnable profile from a built-in preset ID with
// per-rule severity and literal phrase allow/phrases overrides.
func CreatePresetProfile(presetID string, overrides map[string]RuleSetting) (*Profile, error) {
	var found *preset
	for i := range reviewPresets {
		if reviewPresets[i].id == presetID {
			found = &reviewPresets[i]
			break
		}
	}
	if found == nil {
		return nil, errors.New("Unknown Fair Copy preset")
	}
	known := make(map[string]bool, len(found.rules))
	for _, e := range found.rules {
		known[e.id] = true
	}
	for id := range overrides {
		if !known[id] {
			return nil, errors.New("Unknown rule ID for this preset")
		}
	}
	inner := &profile{id: found.id, context: found.context}
	for _, e := range found.rules {
		sev := e.severity
		var allow, extra []string
		if ov, ok := overrides[e.id]; ok {
			if ov.Severity != "" {
				if ov.Severity != "off" && ov.Severity != "warn" && ov.Severity != "error" {
					return nil, errors.New("Invalid rule severity")
				}
				sev = ov.Severity
			}
			allow = ov.Allow
			extra = ov.Phrases
		}
		r := resolvePresetRuleWithOptions(e, allow, extra)
		inner.rules = append(inner.rules, resolvedRule{rule: r, severity: sev})
	}
	return &Profile{id: inner.id, context: inner.context, inner: inner}, nil
}

func resolvePresetRuleWithOptions(e presetEntry, allow, extra []string) *rule {
	baseList := catalogPhrases(e.catalog)
	if baseList == nil || (len(allow) == 0 && len(extra) == 0) {
		r := ruleCatalog[e.catalog]
		if e.presented {
			msg, help := e.message, e.help
			if msg == "" {
				msg = r.description
			}
			if help == "" {
				help = r.help
			}
			return presentedAs(r, e.id, msg, help)
		}
		return r
	}
	allowed := map[string]bool{}
	for _, a := range allow {
		allowed[strings.ToLower(a)] = true
	}
	seen := map[string]bool{}
	var merged []string
	addCandidate := func(p string) {
		if seen[p] {
			return
		}
		seen[p] = true
		if strings.TrimFunc(p, isJSSpace) == "" {
			return
		}
		if !allowed[strings.ToLower(p)] {
			merged = append(merged, p)
		}
	}
	for _, p := range baseList {
		addCandidate(p)
	}
	for _, p := range extra {
		addCandidate(p)
	}
	baseRule := ruleCatalog[e.catalog]
	msg, help := e.message, e.help
	if msg == "" {
		msg = baseRule.description
	}
	if help == "" {
		help = baseRule.help
	}
	return phraseRule(e.id, msg, merged, help)
}

func catalogPhrases(catalog string) []string {
	switch catalog {
	case "formal-phrases":
		return formalChatPhrases
	case "assistant-phrases":
		return assistantPhrases
	case "sales-phrases":
		return salesPhrases
	default:
		return nil
	}
}

// ReviewTextWithProfiles runs the version 1 reviewTextJSON contract against
// the built-in presets plus any caller-supplied voice profiles.
func ReviewTextWithProfiles(input string, extraProfiles ...*Profile) (out string) {
	defer func() {
		if recover() != nil {
			out = errorJSON(nil)
		}
	}()
	m, err := parseBounded(input)
	if err != nil {
		return errorJSON(err)
	}
	profs := make(map[string]*profile, len(presetProfiles)+len(extraProfiles))
	for k, v := range presetProfiles {
		profs[k] = v
	}
	for _, ep := range extraProfiles {
		if ep != nil && ep.inner != nil {
			profs[ep.id] = ep.inner
		}
	}
	res, err := reviewTextWithMap(m, profs)
	if err != nil {
		return errorJSON(err)
	}
	return res
}

func reviewTextWithMap(m map[string]json.RawMessage, profs map[string]*profile) (string, error) {
	for k := range m {
		switch k {
		case "version", "text", "context", "profile":
		default:
			return "", &reviewFailure{code: errInvalid}
		}
	}
	if !isNumberOne(m["version"]) {
		return "", &reviewFailure{code: errInvalid}
	}
	text, ok := jsonString(m["text"])
	if !ok {
		return "", &reviewFailure{code: errInvalid}
	}
	context, hasContext := "", false
	if raw, present := m["context"]; present {
		c, ok := jsonString(raw)
		if !ok || !isReviewContext(c) {
			return "", &reviewFailure{code: errInvalid}
		}
		context, hasContext = c, true
	}
	profileID := ""
	if raw, present := m["profile"]; present {
		p, ok := jsonString(raw)
		if !ok {
			return "", &reviewFailure{code: errInvalid}
		}
		profileID = p
	} else if hasContext {
		profileID = contextPresets[context]
	} else {
		profileID = contextPresets[defaultReviewContext]
	}
	pr := profs[profileID]
	if pr == nil || (hasContext && pr.context != context) {
		return "", &reviewFailure{code: errInvalid}
	}
	applied := pr.context
	if applied == "" {
		applied = "custom"
	}
	fail := func(err error) error {
		if f, ok := err.(*reviewFailure); ok {
			f.profile, f.context = pr.id, applied
		}
		return err
	}
	b, err := buildResult(text, pr, applied)
	if err != nil {
		return "", fail(err)
	}
	out := b.reviewJSON()
	if n := utf8ByteLength(out) + outputLineBreak; n > OutputBytes {
		return "", fail(limitExceeded("output", n, true))
	}
	return out, nil
}
