package main

import (
	"math/big"
	"regexp"

	"github.com/ppicom/mercadona-mcp/internal/mercadona"
)

var euros = regexp.MustCompile(`^[0-9]{1,8}([.][0-9]{1,2})?$`)

func positiveEuros(s string) *big.Rat {
	if !euros.MatchString(s) {
		return nil
	}
	n, ok := new(big.Rat).SetString(s)
	if !ok || n.Sign() <= 0 {
		return nil
	}
	return n
}

type review struct {
	mercadona.Checkout
	Limit      string `json:"max_order_eur,omitempty"`
	Comparison string `json:"estimate_vs_limit"`
	Automatic  bool   `json:"automatic_ordering_enabled"`
	Action     string `json:"required_action"`
}

func reviewSpending(c mercadona.Checkout, cfg config) review {
	r := review{Checkout: c, Limit: cfg.Limit, Comparison: "no_limit", Action: "Review the final charge and complete the order yourself in Mercadona."}
	total, limit := positiveEuros(c.Total), positiveEuros(cfg.Limit)
	switch {
	case total == nil:
		r.Comparison = "unknown"
	case limit == nil:
	case total.Cmp(limit) > 0:
		r.Comparison = "over"
	case total.Cmp(limit) == 0:
		r.Comparison = "equal"
	default:
		r.Comparison = "below"
	}
	return r
}
