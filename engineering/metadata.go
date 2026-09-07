package engineering

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"reflect"
	"sort"
	"strconv"
	"strings"
)

type Input struct {
	ID    string   `json:"id"`
	Forms []string `json:"forms"`
	Type  string   `json:"type"`
}
type Group struct {
	Form   string   `json:"form"`
	Inputs []string `json:"inputs"`
}
type Context struct {
	Inputs []Input `json:"inputs"`
	Groups []Group `json:"groups,omitempty"`
}
type Participant struct {
	Name string `json:"name"`
	Type string `json:"type"`
}
type Accumulation struct {
	Initial      string `json:"initial"`
	Contribution string `json:"contribution"`
	Update       string `json:"update"`
}

type Term struct {
	Accumulation *Accumulation `json:"accumulation,omitempty"`
	ResultForms  []string      `json:"result_forms,omitempty"`
	ID           string        `json:"id"`
	Canonical    string        `json:"canonical"`
	Forms        []string      `json:"forms"`
	Category     string        `json:"category"`
	Operation    string        `json:"operation"`
	Participants []Participant `json:"participants"`
	Definition   string        `json:"definition"`
	Scope        string        `json:"scope,omitempty"`
	Realization  *Realization  `json:"realization,omitempty"`
}
type Vocabulary struct {
	ID                     string            `json:"id"`
	Terms                  []Term            `json:"terms"`
	Definitions            []Definition      `json:"definitions,omitempty"`
	ScalarPreparationForms []string          `json:"scalar_preparation_result_forms,omitempty"`
	Sources                map[string]string `json:"-"`
}
type Policy struct {
	ID          string            `json:"id"`
	Storage     string            `json:"storage"`
	Lookup      string            `json:"lookup"`
	Choices     map[string]string `json:"choices"`
	Deferred    []string          `json:"deferred"`
	Realization Realization       `json:"realization"`
}
type Profile struct {
	ID       string            `json:"id"`
	Defaults map[string]string `json:"defaults"`
	Storage  map[string]string `json:"storage"`
	Policies []Policy          `json:"policies"`
}

// Frames seal the semantic operations and categories, not technical spellings.
// The manifest supplies all admitted spellings; no executable callbacks exist.
var frames = map[string]map[string][]Participant{
	"integer_concept":     {"produce": {{"source", "sequence<int64>"}, {"result", "int64"}}, "parameterized_produce": {{"parameter", "int64"}, {"source", "sequence<int64>"}, {"result", "int64"}}},
	"aggregation":         {"accumulate_scalar": {{"source", "sequence<int64>"}, {"result", "int64"}}},
	"inclusion":           {"include": {{"value", "int64"}}},
	"sequence_concept":    {"produce": {{"source", "sequence<int64>"}, {"result", "sequence<int64>"}}, "parameterized_produce": {{"parameter", "int64"}, {"source", "sequence<int64>"}, {"result", "sequence<int64>"}}},
	"integer_relation":    {"greater_than": {{"left", "int64"}, {"right", "int64"}, {"result", "boolean"}}},
	"retention_reference": {"sequence": {{"store", "sequence<int64>"}}},
	"production":          {"produce": {{"source", "sequence<int64>"}, {"result", "sequence<int64>"}}},
	"retention":           {"retain": {{"value", "int64"}, {"store", "sequence<int64>"}}},
	"absence":             {"absent": {{"value", "int64"}, {"store", "integer_store"}, {"result", "boolean"}}},
	"convention":          {"witness": {{"test", "boolean"}, {"result", "boolean"}}, "accumulate": {{"value", "int64"}, {"store", "integer_store"}}, "relative": {{"earlier", "occurrence<int64>"}, {"later", "occurrence<int64>"}}},
	"outcome_unary":       {"duplicate_property": {{"source", "sequence<int64>"}, {"result", "boolean"}}},
	"outcome_binary":      {"shared_property": {{"first", "sequence<int64>"}, {"second", "sequence<int64>"}, {"result", "boolean"}}},
	"membership_relation": {"membership": {{"value", "int64"}, {"store", "integer_store"}, {"result", "boolean"}}},
	"membership_noun":     {"membership": {{"value", "int64"}, {"store", "integer_store"}, {"result", "boolean"}}},
	"comparison":          {"equality": {{"left", "int64"}, {"right", "int64"}, {"result", "boolean"}}},
	"equality_relation":   {"equality": {{"left", "int64"}, {"right", "int64"}, {"result", "boolean"}}},
	"traversal":           {"traverse": {{"source", "sequence<int64>"}, {"current", "occurrence<int64>"}}},
	"construction":        {"build": {{"source", "sequence<int64>"}, {"store", "integer_store"}}, "collect": {{"source", "sequence<int64>"}, {"store", "sequence<int64>"}}},
	"storage":             {"set": {{"store", "set<int64>"}}, "sequence": {{"store", "sequence<int64>"}}},
	"store_reference":     {"set": {{"store", "set<int64>"}}, "sequence": {{"store", "sequence<int64>"}}},
	"lookup":              {"linear": {{"value", "int64"}, {"store", "sequence<int64>"}, {"result", "boolean"}}},
	"occurrence":          {"occurrence": {{"current", "occurrence<int64>"}}},
	"value":               {"value": {{"current", "int64"}}},
	"values":              {"values": {{"source", "sequence<int64>"}}},
	"pair_match":          {"pair_match": {{"left", "occurrence<int64>"}, {"right", "occurrence<int64>"}}},
	"value_match":         {"value_match": {{"current", "int64"}}},
	"present":             {"membership": {{"value", "int64"}, {"store", "integer_store"}, {"result", "boolean"}}},
	"update":              {"insert": {{"value", "int64"}, {"store", "integer_store"}}},
}

func Decode(data []byte, dst any) error {
	// Reject duplicate object keys rather than silently taking the last value.
	d := json.NewDecoder(bytes.NewReader(data))
	d.UseNumber()
	var walk func() error
	walk = func() error {
		t, e := d.Token()
		if e != nil {
			return e
		}
		if delim, ok := t.(json.Delim); ok {
			if delim == '{' {
				seen := map[string]bool{}
				for d.More() {
					k, e := d.Token()
					if e != nil {
						return e
					}
					s := k.(string)
					if seen[s] {
						return fmt.Errorf("duplicate JSON key %q", s)
					}
					seen[s] = true
					if e = walk(); e != nil {
						return e
					}
				}
			} else if delim == '[' {
				for d.More() {
					if e := walk(); e != nil {
						return e
					}
				}
			} else {
				return fmt.Errorf("unexpected delimiter")
			}
			_, e = d.Token()
			return e
		}
		return nil
	}
	if e := walk(); e != nil {
		return e
	}
	if _, e := d.Token(); e != io.EOF {
		return fmt.Errorf("trailing JSON")
	}
	d = json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	return d.Decode(dst)
}
func metadataError(path, msg string) error {
	return &Diagnostic{Category: "metadata", Message: msg, At: Origin{Kind: "metadata", Path: path}}
}
func phraseKey(form string) (string, error) {
	ts, err := lex(form)
	if err != nil || len(ts) < 2 {
		return "", fmt.Errorf("expected a nonempty word phrase")
	}
	words := []string{}
	for _, t := range ts[:len(ts)-1] {
		for i, c := range t.text {
			if (c < 'a' || c > 'z') && (c != '-' || i == 0 || i == len(t.text)-1) {
				return "", fmt.Errorf("phrases contain words only")
			}
		}
		words = append(words, t.text)
	}
	return strings.Join(words, " "), nil
}
func validate(v Vocabulary, p Profile, c Context) error {
	if v.ID == "" || p.ID == "" {
		return metadataError("metadata", "vocabulary and profile need identities")
	}
	ids := map[string]bool{}
	operations := map[string]bool{}
	forms := map[string][]string{}
	for i, t := range v.Terms {
		path := fmt.Sprintf("vocabulary.terms[%d]", i)
		if t.Category == "store_reference" {
			if t.Scope != "maintained" && t.Scope != "completed" {
				return metadataError(path, "store reference needs an explicit scope")
			}
		} else if t.Scope != "" {
			return metadataError(path, "scope only belongs to a store reference")
		}
		if t.Category == "aggregation" {
			if t.Accumulation == nil || t.Accumulation.Initial != "zero" || t.Accumulation.Update != "checked_int64_add" || (t.Accumulation.Contribution != "one" && t.Accumulation.Contribution != "current_value") {
				return metadataError(path, "aggregation requires zero initialization, int64 one/current_value contribution, and checked addition")
			}
		} else if t.Accumulation != nil {
			return metadataError(path, "accumulation only belongs to aggregation terms")
		}
		if t.Realization != nil && t.Category != "lookup" && t.Category != "sequence_concept" && t.Category != "integer_concept" {
			return metadataError(path, "only lookup and sequence/integer concept terms select realizations")
		}
		if t.Category == "integer_concept" && (t.Realization == nil || t.Realization.Kind != "composed") {
			return metadataError(path, "integer concept needs a source realization")
		}
		if t.Category == "sequence_concept" {
			if t.Realization == nil || t.Realization.Kind != "composed" || len(t.ResultForms) == 0 {
				return metadataError(path, "sequence concept needs a source realization and result reference forms")
			}
		}
		if t.Category == "sequence_concept" || t.Category == "integer_concept" && len(t.ResultForms) > 0 {
			seen := map[string]bool{}
			for _, form := range t.ResultForms {
				key, err := phraseKey(form)
				if err != nil || seen[key] {
					return metadataError(path, "invalid or duplicate result reference form")
				}
				seen[key] = true
			}
		} else if len(t.ResultForms) != 0 {
			return metadataError(path, "result forms only belong to sequence/integer concepts")
		}
		operations[t.Category+"/"+t.Operation] = true
		f, ok := frames[t.Category][t.Operation]
		matchesFrame := reflect.DeepEqual(f, t.Participants)
		if t.Category == "sequence_concept" || t.Category == "integer_concept" {
			matchesFrame = sameFrame(f, t.Participants)
		}
		if _, _, _, parameterized := parameterizedSequenceParticipants(t); parameterized {
			ok, matchesFrame = true, true
		}
		if _, _, _, external := externallyParameterizedIntegerParticipants(t); external {
			ok, matchesFrame = true, true
		}
		// Integer concepts retain their historical integer shapes and admit one
		// bounded pair-state update frame for accumulation.
		if t.Category == "integer_concept" && t.Operation == "produce" {
			if _, unary := unaryIntegerParticipant(t); unary {
				ok, matchesFrame = true, true
			}
			if _, state, transition := stateTransitionParticipant(t); transition && state == "pair<int64,int64>" {
				ok, matchesFrame = true, true
			}
			if _, binary := binaryIntegerParticipants(t); binary {
				ok, matchesFrame = true, true
			}
			if _, state, update := accumulationUpdateParticipants(t); update && state == "pair<int64,int64>" {
				ok, matchesFrame = true, true
			}
			if _, _, _, transition := sequenceStateTransitionParticipants(t); transition {
				ok, matchesFrame = true, true
			}
			if _, _, _, _, transition := parameterizedSequenceStateTransitionParticipants(t); transition {
				ok, matchesFrame = true, true
			}
		}
		if !ok || !matchesFrame {
			return metadataError(path, "unsupported category, operation, or participant frame")
		}
		if t.ID == "" || ids[t.ID] || t.Definition == "" || t.Canonical == "" || len(t.Forms) == 0 {
			return metadataError(path, "missing or duplicate term identity/definition/forms")
		}
		ids[t.ID] = true
		canonical := false
		for _, form := range t.Forms {
			if form == t.Canonical {
				canonical = true
			}
			norm, e := phraseKey(form)
			if e != nil {
				return metadataError(path, "invalid term form")
			}
			for _, old := range forms[t.Category] {
				if norm == old || strings.HasPrefix(norm, old+" ") || strings.HasPrefix(old, norm+" ") {
					// Integer concepts are candidate declarations in scalar and
					// recurrence positions. Preserve their collisions for the parser's
					// ambiguity-before-type diagnostic instead of rejecting metadata
					// before the use site is known.
					if t.Category != "integer_concept" {
						return metadataError(path, "overlapping forms in grammatical category")
					}
				}
			}
			forms[t.Category] = append(forms[t.Category], norm)
		}
		if !canonical {
			return metadataError(path, "canonical term must be an admitted form")
		}
	}
	seenPreparationForms := map[string]bool{}
	for _, form := range v.ScalarPreparationForms {
		key, err := phraseKey(form)
		if err != nil || seenPreparationForms[key] {
			return metadataError("vocabulary.scalar_preparation_result_forms", "invalid or duplicate scalar preparation result-reference form")
		}
		seenPreparationForms[key] = true
	}
	required := []string{}
	for category, ops := range frames {
		// Collection vocabulary is opt-in; historical manifests remain valid.
		if category == "integer_concept" || category == "aggregation" || category == "inclusion" || category == "integer_relation" || category == "sequence_concept" || category == "production" || category == "retention" || category == "absence" || category == "retention_reference" {
			continue
		}
		for op := range ops {
			required = append(required, category+"/"+op)
		}
	}
	sort.Strings(required)
	for _, key := range required {
		if !operations[key] {
			return metadataError("vocabulary", "missing category/operation "+key)
		}
	}
	for _, family := range [][]string{{"comparison", "construction", "traversal"}, {"pair_match", "value_match", "value"}, {"absence", "integer_relation"}, {"production", "aggregation"}} {
		seen := []string{}
		for _, category := range family {
			for _, form := range forms[category] {
				for _, old := range seen {
					if form == old || strings.HasPrefix(form, old+" ") || strings.HasPrefix(old, form+" ") {
						return metadataError("vocabulary", "overlapping forms in a shared grammar position")
					}
				}
				seen = append(seen, form)
			}
		}
	}
	defaults := map[string]string{"traversal_order": "increasing_position", "pair_order": "earlier_then_later", "input_preservation": "read_only_stable", "store_lifetime": "private_until_check_returns", "phase_order": "complete_before_next", "resources": "sufficient_resources_assumed"}
	if !reflect.DeepEqual(defaults, p.Defaults) {
		return metadataError("profile.defaults", "unsupported or missing shared convention")
	}
	policyIDs := map[string]Policy{}
	for _, pol := range p.Policies {
		if pol.ID == "" {
			return metadataError("profile.policies", "missing identity")
		}
		if _, ok := policyIDs[pol.ID]; ok {
			return metadataError("profile.policies", "duplicate policy identity")
		}
		if pol.Storage != "set" && pol.Storage != "sequence" {
			return metadataError("profile.policies", "unsupported storage")
		}
		if pol.Storage == "set" {
			count, err := strconv.ParseUint(pol.Choices["bucket_count"], 10, 32)
			if err != nil || count == 0 {
				return metadataError("profile.policies", "bucket count must be positive uint32")
			}
			if pol.Lookup != "bucket_chain" || len(pol.Choices) != 8 || pol.Choices["representation"] != "separate_chaining" || pol.Choices["bucket_count"] == "" || pol.Choices["hash"] != "unsigned_twos_complement_modulo_bucket_count" || pol.Choices["collision_order"] != "head_to_tail_until_equal_or_exhausted" || pol.Choices["insert"] != "append_absent_key_noop_present" || pol.Choices["resize"] != "none" || pol.Choices["seed"] != "none" || pol.Choices["equality"] != "exact_int64" {
				return metadataError("profile.policies", "incomplete hash policy")
			}
			if !reflect.DeepEqual(pol.Deferred, []string{"complete_operational_body", "compositional_construction", "memory_layout", "backend_realization"}) {
				return metadataError("profile.policies", "hash operational body must be visibly deferred")
			}
		} else if pol.Lookup != "linear" || !reflect.DeepEqual(pol.Deferred, []string{"physical_storage", "backend_realization"}) || !reflect.DeepEqual(pol.Choices, map[string]string{"insert": "append_all_occurrences", "lookup_order": "increasing_position", "equality": "exact_int64"}) {
			return metadataError("profile.policies", "incomplete collected-sequence policy")
		}
		policyIDs[pol.ID] = pol
	}
	if len(p.Storage) != 2 {
		return metadataError("profile.storage", "select set and sequence policies")
	}
	for _, kind := range []string{"set", "sequence"} {
		pol, ok := policyIDs[p.Storage[kind]]
		if !ok || pol.Storage != kind {
			return metadataError("profile.storage", "missing or incompatible storage policy")
		}
	}
	ids = map[string]bool{}
	names := map[string]bool{}
	for i, in := range c.Inputs {
		if in.Type != "int64" && in.Type != "pair<int64,int64>" && in.Type != "sequence<int64>" && in.Type != "sequence<sequence<int64>>" && in.Type != "boolean" && in.Type != "sequence<boolean>" {
			return metadataError(fmt.Sprintf("context.inputs[%d]", i), "unknown input type")
		}
		if in.ID == "" || ids[in.ID] || len(in.Forms) == 0 {
			return metadataError(fmt.Sprintf("context.inputs[%d]", i), "missing or duplicate input identity")
		}
		ids[in.ID] = true
		for _, f := range in.Forms {
			n, err := phraseKey(f)
			if err != nil || names[n] {
				return metadataError("context.inputs", "missing or duplicate input reference")
			}
			names[n] = true
		}
	}
	for _, g := range c.Groups {
		name, err := phraseKey(g.Form)
		if err != nil || names[name] || len(g.Inputs) != 2 {
			return metadataError("context.groups", "group needs two inputs and a unique form")
		}
		names[name] = true
		for _, id := range g.Inputs {
			if !ids[id] {
				return metadataError("context.groups", "unknown input in group")
			}
		}
	}
	return nil
}

// Participant names are semantic roles; their metadata order is immaterial.
func sameFrame(want, got []Participant) bool {
	if len(want) != len(got) {
		return false
	}
	seen := map[string]string{}
	for _, p := range got {
		if _, exists := seen[p.Name]; exists {
			return false
		}
		seen[p.Name] = p.Type
	}
	for _, p := range want {
		if seen[p.Name] != p.Type {
			return false
		}
	}
	return true
}
