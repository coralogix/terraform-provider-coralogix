package generator

import (
	"github.com/coralogix/coralogix-management-sdk/iac/issue"
	"github.com/coralogix/coralogix-management-sdk/iac/model"
	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"

	"github.com/coralogix/terraform-provider-coralogix/tools/iac-codegen/internal/overrides"
)

// withUpdateIDFromContract reads where the Update of an existing resource takes the id. An older
// API takes it in the body (PUT /widgets with {"id": ...}), and the key api.updateIDInBody says so.
// When the file does not have the key, the contract decides: an Update path with no id parameter
// takes the id in the body. The API can then move the id to the path (a PATCH /widgets/{id} that
// replaces a body-id PUT) and the same file generates both contracts. A file that has the key
// still fails closed when the Update body has no id.
//
// A new resource (file is nil) always takes the id in the path.
func withUpdateIDFromContract(doc *v3.Document, component string, ids model.OperationIDs, file *overrides.File, policy model.Policy) (*overrides.File, model.Policy) {
	if file == nil || file.API.UpdateIDInBody {
		return file, policy
	}
	if !hasCode(model.ValidateWithPolicy(doc, component, ids, policy), "UPDATE_ID_IN_BODY_UNSUPPORTED") {
		return file, policy
	}
	inferred := *file
	inferred.API.UpdateIDInBody = true
	policy.UpdateIDInBody = true
	return &inferred, policy
}

// hasCode reports whether the report has an issue with the code.
func hasCode(report issue.Report, code string) bool {
	for _, i := range report {
		if i.Code == code {
			return true
		}
	}
	return false
}
