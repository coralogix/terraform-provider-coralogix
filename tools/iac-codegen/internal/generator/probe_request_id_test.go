package generator

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/coralogix/coralogix-management-sdk/iac/model"
)

// requestIDContractWithoutKey removes the idempotency key of the Create body from the contract of requestidthing.
func requestIDContractWithoutKey(t *testing.T) []byte {
	t.Helper()
	spec, err := os.ReadFile(filepath.Join("testdata", "requestidthing.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	key := regexp.MustCompile(`(?s)                requestId:\n.*?x-coralogix-presence: true\n`)
	if !key.Match(spec) {
		t.Fatal("the contract has no key to remove")
	}
	return key.ReplaceAll(spec, nil)
}

// The change adds requestId to the Create body, an inline schema here, and only to that body.
func TestProbeMutateAddsTheRequestIDToTheCreateBody(t *testing.T) {
	data := requestIDContractWithoutKey(t)
	if bytes.Contains(data, []byte("requestId:")) {
		t.Fatal("the fixture still has a key")
	}
	out, err := probeMutate(data, ProbeRequestID, [][]string{{"RequestIdThingsService_CreateRequestIdThing"}})
	if err != nil {
		t.Fatal(err)
	}
	if got := bytes.Count(out, []byte("requestId:")); got != 1 {
		t.Fatalf("requestId is in %d places, want 1:\n%s", got, out)
	}
	if _, err := model.Load(out); err != nil {
		t.Fatalf("the changed contract does not load: %v", err)
	}
	// A body that has the key stays as it is.
	again, err := probeMutate(out, ProbeRequestID, [][]string{{"RequestIdThingsService_CreateRequestIdThing"}})
	if err != nil || bytes.Count(again, []byte("requestId:")) != 1 {
		t.Fatalf("a second change added another key: %v", err)
	}
}

// A Create body that Update shares has the key in both places, so it is no create-only key and the
// change leaves the resource out.
func TestProbeRequestIDSkipsASharedBody(t *testing.T) {
	shared := &model.Resource{
		Create: model.Operation{Method: "POST", OperationID: "S_Create", Body: "Body"},
		Update: model.Operation{Method: "PUT", OperationID: "S_Update", Body: "Body"},
	}
	if got := probeRequestIDTargets(shared); got != nil {
		t.Fatalf("targets = %v, want none for a shared body", got)
	}
	own := &model.Resource{
		Create: model.Operation{Method: "POST", OperationID: "S_Create", Body: "inline"},
		Update: model.Operation{Method: "PUT", OperationID: "S_Update", Body: "inline"},
	}
	if got := probeRequestIDTargets(own); len(got) != 1 || got[0][0] != "S_Create" {
		t.Fatalf("targets = %v, want the Create operation", got)
	}
}

// One call that sets the resource is both Create and Update, so the change leaves it out.
func TestProbeRequestIDSkipsOneCallForBothWrites(t *testing.T) {
	set := &model.Resource{
		Create: model.Operation{Method: "POST", OperationID: "S_Set", Body: "inline"},
		Update: model.Operation{Method: "POST", OperationID: "S_Set", Body: "inline"},
	}
	if got := probeRequestIDTargets(set); got != nil {
		t.Fatalf("targets = %v, want none", got)
	}
	// An Update that the model implies from the Create call has the path and the method of Create.
	implied := &model.Resource{
		Create: model.Operation{Method: "POST", Path: "/v1/thing", OperationID: "S_Set", Body: "inline"},
		Update: model.Operation{Method: "POST", Path: "/v1/thing", OperationID: "S_Other", Body: "inline"},
	}
	if got := probeRequestIDTargets(implied); got != nil {
		t.Fatalf("targets = %v, want none for one path and method", got)
	}
}
