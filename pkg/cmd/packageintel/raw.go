package packageintel

import (
	"encoding/json"
	"fmt"
	"maps"
)

// rawBody is a response body as the server sent it: its top-level fields,
// each as sent. The commands print from it, not from the SDK's typed
// structs, so a field the SDK does not model, or an explicit null, still
// reaches the user.
type rawBody map[string]json.RawMessage

func parseRaw(body json.RawMessage) (rawBody, error) {
	var fields rawBody
	if err := json.Unmarshal(body, &fields); err != nil {
		return nil, fmt.Errorf("decoding response: %w", err)
	}
	if fields == nil { // a body of null
		fields = rawBody{}
	}
	return fields, nil
}

// rawRows returns the data rows of each body, in order, as sent. A null or
// absent data holds no rows.
func rawRows(bodies ...json.RawMessage) ([]json.RawMessage, error) {
	rows := []json.RawMessage{}
	for _, body := range bodies {
		fields, err := parseRaw(body)
		if err != nil {
			return nil, err
		}
		var page []json.RawMessage
		if data, ok := fields["data"]; ok {
			if err := json.Unmarshal(data, &page); err != nil {
				return nil, fmt.Errorf("decoding data: %w", err)
			}
		}
		rows = append(rows, page...)
	}
	return rows, nil
}

// rawData returns body's data as sent: null when absent.
func rawData(body json.RawMessage) (json.RawMessage, error) {
	fields, err := parseRaw(body)
	if err != nil {
		return nil, err
	}
	if data, ok := fields["data"]; ok {
		return data, nil
	}
	return json.RawMessage("null"), nil
}

// rawEnvelope returns body with data set to rows, _meta.total_documents set
// to len(rows) and _meta's other fields set from meta; every other field
// stays as sent. It is --full's output for several pages or requests under
// one _meta.
func rawEnvelope(body json.RawMessage, rows []json.RawMessage, meta map[string]any) (rawBody, error) {
	fields, err := parseRaw(body)
	if err != nil {
		return nil, err
	}
	out := maps.Clone(fields)

	data, err := json.Marshal(rows)
	if err != nil {
		return nil, err
	}
	out["data"] = data

	var metaFields map[string]json.RawMessage
	if raw, ok := fields["_meta"]; ok {
		if err := json.Unmarshal(raw, &metaFields); err != nil {
			return nil, fmt.Errorf("decoding _meta: %w", err)
		}
	}
	if metaFields == nil { // absent, or "_meta": null
		metaFields = map[string]json.RawMessage{}
	}
	set := maps.Clone(meta)
	if set == nil {
		set = map[string]any{}
	}
	set["total_documents"] = len(rows)
	for key, value := range set {
		encoded, err := json.Marshal(value)
		if err != nil {
			return nil, err
		}
		metaFields[key] = encoded
	}
	encodedMeta, err := json.Marshal(metaFields)
	if err != nil {
		return nil, err
	}
	out["_meta"] = encodedMeta
	return out, nil
}
