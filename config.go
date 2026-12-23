package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"time"
)

type config struct {
	Postal     string     `json:"postal_code"`
	Chrome     string     `json:"chrome_path"`
	Receipts   string     `json:"receipt_dir"`
	LogFile    string     `json:"log_file"`
	LogLevel   slog.Level `json:"log_level"`
	Auto       bool       `json:"auto_order"`
	Limit      string     `json:"max_order_eur"`
	Categories string     `json:"category_ttl"`
	Products   string     `json:"product_ttl"`
	Searches   string     `json:"search_ttl"`
}

func loadConfig() (config, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return config{}, err
	}
	dir = filepath.Join(dir, "mercadona-mcp")
	c := config{Receipts: filepath.Join(dir, "receipts"), Categories: "24h", Products: "1h", Searches: "15m"}
	path := os.Getenv("MERCADONA_CONFIG")
	optional := path == ""
	if optional {
		path = filepath.Join(dir, "config.json")
	}
	raw, err := os.ReadFile(path)
	if err == nil {
		d := json.NewDecoder(bytes.NewReader(raw))
		d.DisallowUnknownFields()
		if d.Decode(&c) != nil || d.Decode(new(any)) != io.EOF || string(bytes.TrimSpace(raw)) == "null" {
			return c, errors.New("invalid configuration file")
		}
	} else if !optional || !os.IsNotExist(err) {
		return c, err
	}
	for key, p := range map[string]*string{"POSTAL_CODE": &c.Postal, "CHROME_PATH": &c.Chrome, "RECEIPT_DIR": &c.Receipts, "LOG_FILE": &c.LogFile, "MAX_ORDER_EUR": &c.Limit, "CATEGORY_TTL": &c.Categories, "PRODUCT_TTL": &c.Products, "SEARCH_TTL": &c.Searches} {
		if v, ok := os.LookupEnv("MERCADONA_" + key); ok {
			*p = v
		}
	}
	if v, ok := os.LookupEnv("MERCADONA_AUTO_ORDER"); ok {
		c.Auto, err = strconv.ParseBool(v)
		if err != nil {
			return c, errors.New("invalid automatic ordering setting")
		}
	}
	if v, ok := os.LookupEnv("MERCADONA_LOG_LEVEL"); ok && c.LogLevel.UnmarshalText([]byte(v)) != nil {
		return c, errors.New("invalid log level")
	}
	for _, v := range []string{c.Categories, c.Products, c.Searches} {
		if t, e := time.ParseDuration(v); e != nil || t < 0 {
			return c, errors.New("invalid cache duration")
		}
	}
	if c.Receipts == "" || !regexp.MustCompile(`^([0-9]{5})?$`).MatchString(c.Postal) {
		return c, errors.New("invalid receipt directory or postal code")
	}
	if c.Auto || c.Limit != "" {
		if !regexp.MustCompile(`^[0-9]{1,8}([.][0-9]{1,2})?$`).MatchString(c.Limit) || !regexp.MustCompile("[1-9]").MatchString(c.Limit) {
			return c, errors.New("positive max_order_eur required")
		}
	}
	return c, nil
}
