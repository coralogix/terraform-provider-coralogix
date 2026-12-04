package generator

// EchoIDField returns the field of obj that holds the stored id of an item, or nil. The Update
// request of the item has the field, so a list of these items sends the ids back.
func (obj *convObject) EchoIDField() *convField {
	for _, f := range obj.Fields {
		if f.EchoID && !f.Carried {
			return f
		}
	}
	return nil
}

// EchoIDs reports whether an object that a request sends has an item id to echo, so the generated
// code holds the stored state for Update.
func (d *convData) EchoIDs() bool {
	for _, obj := range d.Objects {
		if obj.EchoIDField() != nil {
			return true
		}
	}
	return false
}
