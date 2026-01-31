package selectedcsv

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/gosom/google-maps-scraper/gmaps"
	"github.com/gosom/scrapemate"
)

// New creates a ResultWriter that writes only the selected columns.
func New(w io.Writer, columns []string, zoneTowns []string) scrapemate.ResultWriter {
	return &writer{out: csv.NewWriter(w), columns: normalize(columns), zoneTowns: normalize(zoneTowns), wroteHeader: false}
}

type writer struct {
	out         *csv.Writer
	columns     []string
	zoneTowns   []string
	wroteHeader bool
}

func (w *writer) Run(ctx context.Context, in <-chan scrapemate.Result) error {
	defer w.out.Flush()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case res, ok := <-in:
			if !ok {
				return nil
			}
			entry, ok := res.Data.(*gmaps.Entry)
			if !ok {
				return fmt.Errorf("invalid data type: %T", res.Data)
			}
			if !w.wroteHeader {
				header := w.columnsDisplay()
				if err := w.out.Write(header); err != nil {
					return err
				}
				w.wroteHeader = true
			}
			row := w.rowFor(entry)
			if err := w.out.Write(row); err != nil {
				return err
			}
		}
	}
}

func normalize(cols []string) []string {
	ans := make([]string, 0, len(cols))
	for _, c := range cols {
		c = strings.TrimSpace(strings.ToLower(c))
		if c != "" {
			ans = append(ans, c)
		}
	}
	return ans
}

func (w *writer) columnsDisplay() []string {
	// Keep original casing for common names
	display := make([]string, 0, len(w.columns))
	for _, c := range w.columns {
		switch c {
		case "phone number":
			display = append(display, "phone number")
		case "google maps link":
			display = append(display, "google maps link")
		case "google business profile link":
			display = append(display, "google business profile link")
		case "social links":
			display = append(display, "social links")
		default:
			display = append(display, strings.Title(c))
		}
	}
	return display
}

func (w *writer) rowFor(e *gmaps.Entry) []string {
	row := make([]string, 0, len(w.columns))
	for _, c := range w.columns {
		row = append(row, w.valueFor(c, e))
	}
	return row
}

func (w *writer) valueFor(col string, e *gmaps.Entry) string {
	switch col {
	case "title":
		return e.Title
	case "category":
		return e.Category
	case "address":
		return e.Address
	case "zone":
		// Use provided zone towns if available; else default to city
		if len(w.zoneTowns) > 0 {
			if z := computeZone(e, w.zoneTowns); z != "" {
				return z
			}
		}
		return e.CompleteAddress.City
	case "phone number":
		return e.Phone
	case "email":
		return strings.Join(e.Emails, ", ")
	case "review count":
		return fmt.Sprintf("%d", e.ReviewCount)
	case "review rating":
		return fmt.Sprintf("%g", e.ReviewRating)
	case "google business profile link":
		// Map to Google Maps place link by default
		if e.Link != "" {
			return e.Link
		}
		return ""
	case "google maps link":
		return e.Link
	case "available on e-commerce":
		if len(e.OrderOnline) > 0 {
			return "Yes"
		}
		return "No"
	case "website":
		return e.WebSite
	case "social links":
		return stringify(e.SocialLinks)
	default:
		return ""
	}
}

func computeZone(e *gmaps.Entry, towns []string) string {
	// Build a list of address-related fields to search
	fields := []string{
		strings.ToLower(e.Address),
		strings.ToLower(e.CompleteAddress.Borough),
		strings.ToLower(e.CompleteAddress.Street),
		strings.ToLower(e.CompleteAddress.City),
		strings.ToLower(e.CompleteAddress.State),
		strings.ToLower(e.CompleteAddress.Country),
	}

	for _, t := range towns {
		tt := strings.ToLower(strings.TrimSpace(t))
		if tt == "" { continue }
		for _, f := range fields {
			if f != "" && strings.Contains(f, tt) {
				return t
			}
		}
	}

	return ""
}

func stringify(v any) string {
	switch val := v.(type) {
	case string:
		return val
	case nil:
		return ""
	default:
		b, _ := json.Marshal(val)
		return string(b)
	}
}
