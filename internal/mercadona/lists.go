package mercadona

import (
	"context"
	"errors"
	"strings"
)

type ShoppingList struct {
	ID       string    `json:"id"`
	Name     string    `json:"name"`
	Products []Product `json:"products,omitempty"`
}

const lists = "shopping-lists/"

func (c *Client) Lists(ctx context.Context, id, wh string) (any, error) {
	if id == "" {
		var v struct {
			Results []ShoppingList `json:"shopping_lists"`
		}
		e := c.account(ctx, "GET", lists, wh, nil, &v)
		return v.Results, e
	}
	if !identifier.MatchString(id) {
		return nil, errors.New("invalid list ID")
	}
	var v ShoppingList
	e := c.account(ctx, "GET", lists+id+"/", wh, nil, &v)
	return v, e
}

type ListEdit struct {
	Action   string `json:"action" jsonschema:"create, delete, add, set or remove"`
	List     string `json:"list_id,omitempty"`
	Name     string `json:"name,omitempty"`
	Product  string `json:"product_id,omitempty"`
	Quantity string `json:"quantity,omitempty"`
}

func (c *Client) EditList(ctx context.Context, wh string, in ListEdit) (any, error) {
	path := lists
	method := "POST"
	var body any
	if in.Action != "create" {
		if !identifier.MatchString(in.List) {
			return nil, errors.New("invalid list ID")
		}
		path += in.List + "/"
	}
	switch in.Action {
	case "create":
		if strings.TrimSpace(in.Name) == "" {
			return nil, errors.New("name is required")
		}
		body = map[string]string{"name": in.Name}
	case "delete":
		method = "DELETE"
	case "add", "set", "remove":
		if !identifier.MatchString(in.Product) {
			return nil, errors.New("invalid product ID")
		}
		path += "products/"
		if in.Action != "add" {
			path += in.Product + "/"
		}
		if in.Action == "remove" {
			method = "DELETE"
			break
		}
		q := amount(in.Quantity)
		if q == nil || q.Sign() <= 0 {
			return nil, errors.New("positive sale quantity required")
		}
		var product Product
		if _, err := c.request(ctx, "GET", "products/"+in.Product+"/", wh, "", nil, &product, true); err != nil {
			return nil, err
		}
		if product.ID != in.Product {
			return nil, errors.New("unexpected product")
		}
		if _, err := validate(product, q); err != nil {
			return nil, err
		}
		values := map[string]any{"quantity": quantity(q)}
		if in.Action == "add" {
			if err := c.account(ctx, "POST", path, wh, map[string]string{"merca_code": in.Product}, nil); err != nil {
				return nil, err
			}
			method = "PUT"
			path += in.Product + "/quantity/"
		} else {
			method = "PUT"
			path += "quantity/"
		}
		body = values
	default:
		return nil, errors.New("unknown shopping list operation")
	}
	var v ShoppingList
	var out any
	if in.Action == "create" {
		out = &v
	}
	if e := c.account(ctx, method, path, wh, body, out); e != nil {
		if in.Action == "add" {
			return nil, errors.New("added product but quantity is uncertain, check the list before setting quantity")
		}
		return nil, e
	}
	if out != nil {
		return v, nil
	}
	return map[string]string{"updated_list": in.List}, nil
}

const regulars = "recommendations/myregulars/"

func (c *Client) Regulars(ctx context.Context, wh string) ([]Product, error) {
	var v []struct{ Product Product }
	e := c.account(ctx, "GET", regulars, wh, nil, &v)
	if e != nil {
		return nil, e
	}
	products := make([]Product, len(v))
	for i, r := range v {
		r.Product.compact()
		products[i] = r.Product
	}
	return products, nil
}
func (c *Client) RemoveRegular(ctx context.Context, wh, id string) (any, error) {
	if !identifier.MatchString(id) {
		return nil, errors.New("invalid product ID")
	}
	e := c.account(ctx, "DELETE", regulars+"products/"+id+"/", wh, nil, nil)
	return map[string]string{"removed_product": id}, e
}
