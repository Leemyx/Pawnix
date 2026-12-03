package intelligence

// EvidenceKind identifies the purpose of a coaching observation independently of its wording.
type EvidenceKind string

const (
	EvidenceContext   EvidenceKind = "context"
	EvidenceThreat    EvidenceKind = "threat"
	EvidencePlan      EvidenceKind = "plan"
	EvidenceSacrifice EvidenceKind = "sacrifice"
)

type CoachingFact struct {
	Kind EvidenceKind
	Text string
}

func evidenceText(facts []CoachingFact) []string {
	if len(facts) == 0 {
		return nil
	}
	notes := make([]string, 0, len(facts))
	for _, fact := range facts {
		notes = append(notes, fact.Text)
	}
	return notes
}
