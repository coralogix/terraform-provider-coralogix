package generator

import "fmt"

// EchoIDField returns the field of obj that holds the stored id of an item, or nil. The Update
// request of the item has the field, so a list of these items sends the ids back.
func (obj *convObject) EchoIDField() *convField { return findEchoID(obj.Fields) }

// findEchoID returns the first field of fields that holds the stored id of an item, or nil.
func findEchoID(fields []*convField) *convField {
	for _, f := range fields {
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

// checkEchoIDPlaces refuses an item id that Update sends back when the collection of the items is
// inside a list, set, or map item. The item has no stable place in the state: the stored item that
// the planned parent item matches is not known where the collection is expanded, so the items would
// get no id and the server would reissue them, against what the description of the id says.
func checkEchoIDPlaces(objects []*convObject) error {
	inItem := map[*convObject]bool{}
	for changed := true; changed; {
		changed = false
		for _, obj := range objects {
			for _, f := range obj.Fields {
				if f.Object == nil || inItem[f.Object] {
					continue
				}
				// An object that an item holds, and an item, are both inside an item.
				if inItem[obj] || holdsItems(f) {
					inItem[f.Object], changed = true, true
				}
			}
		}
	}
	for _, obj := range objects {
		if !inItem[obj] {
			continue
		}
		for _, f := range obj.Fields {
			if f.Conv == convObjects && f.Object != nil && f.Object.EchoIDField() != nil {
				return fmt.Errorf("%s: the items have an id that Update sends back, but the collection is inside a list, set, or map item, where the generator cannot find the stored item of a planned item; remove the id from the Update item component", f.TFName)
			}
		}
	}
	return nil
}

// holdsItems reports whether the field is a list, set, or map of objects.
func holdsItems(f *convField) bool {
	switch f.Conv {
	case convObjects, convKeyedObjects, convObjectMap, convSplitArms:
		return true
	}
	return false
}
