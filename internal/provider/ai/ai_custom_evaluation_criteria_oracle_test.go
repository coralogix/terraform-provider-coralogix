package ai

import (
	"testing"

	aievaluations "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/ai_evaluations_service"
)

// A field that the resource does not model must be reported, so it is not lost on update.
func TestAICustomEvaluationUnknownExampleFields(t *testing.T) {
	type fakeExample struct {
		Conversation *string
		Score        *string
		Weight       *int32
		unexported   string
	}
	w := int32(3)
	got := aiCustomEvaluationUnknownExampleFields(fakeExample{Conversation: aievaluations.PtrString("c"), Weight: &w, unexported: "x"})
	if len(got) != 1 || got[0] != "Weight" {
		t.Fatalf("expected [Weight], got %v", got)
	}
	if got := aiCustomEvaluationUnknownExampleFields(aievaluations.CustomEvaluationExample{
		Conversation: aievaluations.PtrString("c"), Score: aievaluations.PtrString("1"),
	}); len(got) != 0 {
		t.Fatalf("released example fields must pass, got %v", got)
	}
}
