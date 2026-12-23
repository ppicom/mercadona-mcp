package mercadona

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"time"
)

type object = map[string]any

const recordListName = "MCP replay test"

var errInvalidCapture = errors.New("unexpected account response, fixture discarded")
var money = regexp.MustCompile(`^[0-9]{1,4}\.[0-9]{2}$`)

func scrubProduct(p object) object {
	price, _ := p["price_instructions"].(object)
	safe := object{}
	for _, k := range []string{"unit_price", "bulk_price", "min_bunch_amount", "increment_bunch_amount", "selling_method"} {
		if v, ok := price[k]; ok && amount(fmt.Sprint(v)) != nil {
			safe[k] = v
		}
	}
	result := object{"id": "4241", "price_instructions": safe}
	if v, ok := p["published"].(bool); ok {
		result["published"] = v
	}
	if n, ok := p["limit"].(json.Number); ok && amount(n.String()) != nil {
		result["limit"] = n
	}
	return result
}

func scrubCart(o object, request bool) (object, error) {
	lines, ok := o["lines"].([]any)
	if !ok || len(lines) > 1 {
		return nil, errInvalidCapture
	}
	out := object{"id": "cart", "lines": []any{}}
	if _, ok := o["version"].(json.Number); ok {
		out["version"] = 1 + len(lines)
	}
	for _, item := range lines {
		l, _ := item.(object)
		p, _ := l["product"].(object)
		q, ok := l["quantity"].(json.Number)
		if !ok || amount(q.String()) == nil || amount(q.String()).Cmp(amount("4")) != 0 {
			return nil, errInvalidCapture
		}
		row := object{"quantity": q}
		if request {
			if l["product_id"] != "4241" {
				return nil, errInvalidCapture
			}
			row["product_id"] = "4241"
			row["sources"] = nil
		} else {
			if p["id"] != "4241" {
				return nil, errInvalidCapture
			}
			row["product"] = scrubProduct(p)
		}
		if sources, ok := l["sources"].([]any); ok {
			if len(sources) != 4 && len(sources) != 0 {
				return nil, errInvalidCapture
			}
			for _, v := range sources {
				if v != "+SA" {
					return nil, errInvalidCapture
				}
			}
			row["sources"] = sources
		}
		if _, ok := l["version"].(json.Number); ok {
			row["version"] = 1
		}
		if _, ok := l["id"].(json.Number); ok {
			row["id"] = 11
		}
		out["lines"] = []any{row}
	}
	return out, nil
}

func scrubCheckout(o object) (object, error) {
	if o["order_id"] != nil {
		return nil, errInvalidCapture
	}
	cart, _ := o["cart"].(object)
	clean, err := scrubCart(cart, false)
	if err != nil {
		return nil, err
	}
	summary, _ := o["summary"].(object)
	totals := object{}
	for _, k := range []string{"products", "slot", "total"} {
		v, _ := summary[k].(string)
		if !money.MatchString(v) {
			return nil, errInvalidCapture
		}
		totals[k] = v
	}
	result := object{"id": 7, "order_id": nil, "cart": clean, "summary": totals}
	for k, id := range (object{"address": 1, "slot": "slot", "payment_method": 2}) {
		if child, ok := o[k].(object); ok && child["id"] != nil {
			result[k] = object{"id": id}
		} else {
			result[k] = nil
		}
	}
	return result, nil
}

func scrubOrder(o object) (object, error) {
	out := object{"id": 24}
	if n, ok := o["status"].(json.Number); ok && len(n) <= 3 {
		out["status"] = n
	}
	if _, ok := o["status_ui"].(string); ok {
		out["status_ui"] = "example"
	}
	if len(out) == 1 {
		return nil, errInvalidCapture
	}
	return out, nil
}

func scrubHistory(rows []any) ([]object, error) {
	var out []object
	aliases := map[string]string{}
	for _, v := range rows {
		row, _ := v.(object)
		p, _ := row["product"].(object)
		id, _ := p["id"].(string)
		if !productID.MatchString(id) {
			return nil, errInvalidCapture
		}
		if aliases[id] == "" {
			if len(aliases) >= 2 {
				continue
			}
			aliases[id] = fmt.Sprint(100 + len(aliases))
		}
		alias := aliases[id]
		item := object{"product": object{"id": alias}}
		if row["quantity"] != nil {
			item["product_id"] = alias
			item["quantity"] = 1
		}
		out = append(out, item)
		if len(out) == 3 {
			break
		}
	}
	return out, nil
}

func scrubResponse(kind string, raw []byte) (any, error) {
	var value any
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	if d.Decode(&value) != nil {
		return nil, errInvalidCapture
	}
	o, _ := value.(object)
	rows, _ := o["results"].([]any)
	var first object
	if len(rows) > 0 {
		first, _ = rows[0].(object)
	}
	switch kind {
	case "refresh":
		if o["customer_id"] != nil && o["access_token"] != nil && o["refresh_token"] != nil {
			return object{"customer_id": "account", "access_token": "new", "refresh_token": "rotated"}, nil
		}
	case "addresses":
		if first["postal_code"] != nil {
			return object{"results": []object{{"id": 1, "postal_code": "46001"}}}, nil
		}
	case "postal":
		if changed, ok := o["warehouse_changed"].(bool); ok {
			return object{"warehouse_changed": changed}, nil
		}
	case "cards":
		if first["default_card"] == true && first["expiration_status"] == "valid" && first["credit_card_number"] != nil {
			return object{"results": []object{{"id": 2, "credit_card_number": "************0000", "default_card": true, "expiration_status": "valid"}}}, nil
		}
	case "slots":
		var slots struct{ Results []DeliverySlot }
		if json.Unmarshal(raw, &slots) != nil {
			return nil, errInvalidCapture
		}
		for i := len(slots.Results) - 1; i >= 0; i-- {
			s := slots.Results[i]
			if s.usable(time.Now()) && money.MatchString(s.Price) {
				return object{"results": []object{{"id": "slot", "start": "2099-01-01T10:00:00Z", "end": "2099-01-01T11:00:00Z", "available": s.Available, "open": s.Open, "price": s.Price}}}, nil
			}
		}
	case "orders":
		order, err := scrubOrder(first)
		if err != nil {
			return nil, err
		}
		result := object{"results": []object{order}}
		if _, ok := o["next_page"]; ok {
			result["next_page"] = nil
		}
		return result, nil
	case "order":
		return scrubOrder(o)
	case "repeat":
		items, err := scrubHistory(rows)
		return object{"results": items}, err
	case "regulars":
		a, _ := value.([]any)
		return scrubHistory(a)
	case "cart":
		return scrubCart(o, false)
	case "checkout":
		return scrubCheckout(o)
	case "product":
		if o["id"] == "4241" {
			return scrubProduct(o), nil
		}
	case "create":
		if _, ok := o["id"].(string); ok {
			return object{"id": "list"}, nil
		}
	case "lists":
		if a, ok := o["shopping_lists"].([]any); ok {
			lists := []object{}
			for _, v := range a {
				l, _ := v.(object)
				if l["name"] == recordListName {
					lists = append(lists, object{"id": "list", "name": "Test"})
				}
			}
			return object{"shopping_lists": lists}, nil
		}
	case "list":
		if a, ok := o["products"].([]any); ok && o["name"] == recordListName {
			products := []object{}
			for _, v := range a {
				p, _ := v.(object)
				if p["id"] != "4241" {
					return nil, errInvalidCapture
				}
				products = append(products, scrubProduct(p))
			}
			return object{"id": "list", "name": "Test", "products": products}, nil
		}
	case "edit":
		return object{}, nil
	}
	return nil, errInvalidCapture
}

func blankReceipt(data []byte) ([]byte, error) {
	if !regexp.MustCompile(`^%PDF-(1\.[0-7]|2\.0)`).Match(data) || !bytes.HasSuffix(bytes.TrimSpace(data), []byte("%%EOF")) {
		return nil, errInvalidCapture
	}
	var b bytes.Buffer
	fmt.Fprintf(&b, "%s\n", data[:8])
	var offsets []int
	for i, s := range []string{"/Type /Catalog /Pages 2 0 R", "/Type /Pages /Count 1 /Kids [3 0 R]", "/Type /Page /Parent 2 0 R /MediaBox [0 0 300 500]"} {
		offsets = append(offsets, b.Len())
		fmt.Fprintf(&b, "%d 0 obj\n<< %s >>\nendobj\n", i+1, s)
	}
	start := b.Len()
	b.WriteString("xref\n0 4\n0000000000 65535 f \n")
	for _, offset := range offsets {
		fmt.Fprintf(&b, "%010d 00000 n \n", offset)
	}
	fmt.Fprintf(&b, "trailer\n<< /Size 4 /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", start)
	return b.Bytes(), nil
}
