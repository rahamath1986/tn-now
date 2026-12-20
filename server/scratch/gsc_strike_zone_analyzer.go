//go:build ignore

package main

import (
	"encoding/csv"
	"flag"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

type gscRow struct {
	Key         string
	Clicks      float64
	Impressions float64
	CTR         float64
	Position    float64
	LostClicks  float64
	TargetRoute string
}

func parseNum(raw string) float64 {
	clean := strings.TrimSpace(strings.TrimSuffix(strings.ReplaceAll(raw, ",", ""), "%"))
	v, _ := strconv.ParseFloat(clean, 64)
	return v
}

func mapQueryToTN24Route(q string) string {
	low := strings.ToLower(q)
	districts := map[string]string{
		"chennai": "chennai", "சென்னை": "chennai",
		"coimbatore": "coimbatore", "கோவை": "coimbatore", "கோயம்புத்தூர்": "coimbatore",
		"madurai": "madurai", "மதுரை": "madurai",
		"trichy": "tiruchirappalli", "tiruchirappalli": "tiruchirappalli", "திருச்சி": "tiruchirappalli",
		"salem": "salem", "சேலம்": "salem",
		"tirunelveli": "tirunelveli", "நெல்லை": "tirunelveli", "திருநெல்வேலி": "tirunelveli",
		"erode": "erode", "ஈரோடு": "erode",
		"vellore": "vellore", "வேலூர்": "vellore",
		"thanjavur": "thanjavur", "தஞ்சாவூர்": "thanjavur",
		"tiruppur": "tiruppur", "திருப்பூர்": "tiruppur",
		"thoothukudi": "thoothukudi", "tuticorin": "thoothukudi", "தூத்துக்குடி": "thoothukudi",
		"kanyakumari": "kanyakumari", "கன்னியாகுமரி": "kanyakumari",
		"dindigul": "dindigul", "திண்டுக்கல்": "dindigul",
	}
	for token, slug := range districts {
		if strings.Contains(low, token) {
			return "/district/" + slug
		}
	}
	switch {
	case strings.Contains(low, "tnpsc") || strings.Contains(low, "govt job") || strings.Contains(low, "அரசு வேலை") || strings.Contains(low, "holiday"):
		return "/category/civic"
	case strings.Contains(low, "gold") || strings.Contains(low, "silver") || strings.Contains(low, "தங்கம்") || strings.Contains(low, "business"):
		return "/category/business"
	case strings.Contains(low, "politic") || strings.Contains(low, "அரசியல்") || strings.Contains(low, "dmk") || strings.Contains(low, "aiadmk") || strings.Contains(low, "stalin"):
		return "/category/politics"
	case strings.Contains(low, "cricket") || strings.Contains(low, "ipl") || strings.Contains(low, "csk") || strings.Contains(low, "sport") || strings.Contains(low, "விளையாட்டு"):
		return "/category/sports"
	case strings.Contains(low, "cinema") || strings.Contains(low, "movie") || strings.Contains(low, "kollywood") || strings.Contains(low, "சினிமா"):
		return "/category/entertainment"
	case strings.Contains(low, "tech") || strings.Contains(low, "isro") || strings.Contains(low, "ai ") || strings.Contains(low, "தொழில்நுட்ப"):
		return "/category/technical"
	case strings.Contains(low, "crime") || strings.Contains(low, "police") || strings.Contains(low, "குற்ற"):
		return "/category/crime"
	default:
		return "/ (or /category/news)"
	}
}

func loadGSCCSV(path string) ([]gscRow, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	records, err := csv.NewReader(f).ReadAll()
	if err != nil {
		return nil, err
	}
	if len(records) < 2 {
		return nil, nil
	}

	var out []gscRow
	for _, r := range records[1:] {
		if len(r) < 5 {
			continue
		}
		clicks := parseNum(r[1])
		impr := parseNum(r[2])
		ctr := parseNum(r[3])
		pos := parseNum(r[4])
		// Target 4.5% CTR once promoted from pos 8-20 into top 5
		targetClicks := impr * 0.045
		lost := targetClicks - clicks
		if lost < 0 {
			lost = 0
		}
		out = append(out, gscRow{
			Key:         strings.TrimSpace(r[0]),
			Clicks:      clicks,
			Impressions: impr,
			CTR:         ctr,
			Position:    pos,
			LostClicks:  lost,
			TargetRoute: mapQueryToTN24Route(r[0]),
		})
	}
	return out, nil
}

func main() {
	queriesCSV := flag.String("queries", "", "Path to Google Search Console Queries.csv export")
	pagesCSV := flag.String("pages", "", "Path to Google Search Console Pages.csv export")
	minPos := flag.Float64("min-pos", 8.0, "Minimum average position (default 8.0)")
	maxPos := flag.Float64("max-pos", 20.0, "Maximum average position (default 20.0)")
	minImpr := flag.Float64("min-impr", 10, "Minimum impressions filter")
	flag.Parse()

	if *queriesCSV == "" && *pagesCSV == "" {
		fmt.Println("TN24 GSC Strike-Zone (Positions 8-20) & CTR Opportunity Analyzer")
		fmt.Println("Usage:")
		fmt.Println("  1. Click EXPORT -> Download CSV in Google Search Console > Performance")
		fmt.Println("  2. Run: go run server/scratch/gsc_strike_zone_analyzer.go -queries Queries.csv -pages Pages.csv")
		os.Exit(0)
	}

	if *queriesCSV != "" {
		rows, err := loadGSCCSV(*queriesCSV)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Failed to read queries CSV: %v\n", err)
			os.Exit(1)
		}
		var strikeZone []gscRow
		for _, row := range rows {
			if row.Position >= *minPos && row.Position <= *maxPos && row.Impressions >= *minImpr {
				strikeZone = append(strikeZone, row)
			}
		}
		sort.Slice(strikeZone, func(i, j int) bool {
			return strikeZone[i].Impressions > strikeZone[j].Impressions
		})

		fmt.Printf("\n=== PRIORITY 1: STRIKE-ZONE KEYWORDS (Positions %.1f - %.1f) [%d found] ===\n", *minPos, *maxPos, len(strikeZone))
		for i, r := range strikeZone {
			if i >= 25 {
				break
			}
			fmt.Printf("%2d. %-38s | Pos: %5.1f | Impr: %6.0f | Clicks: %4.0f | CTR: %4.2f%% | Est. +%.0f clicks -> Hub: %s\n",
				i+1, r.Key, r.Position, r.Impressions, r.Clicks, r.CTR, r.LostClicks, r.TargetRoute)
		}
	}

	if *pagesCSV != "" {
		rows, err := loadGSCCSV(*pagesCSV)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Failed to read pages CSV: %v\n", err)
			os.Exit(1)
		}
		var lowCTR []gscRow
		for _, row := range rows {
			if row.Impressions >= 30 && row.CTR < 1.5 {
				lowCTR = append(lowCTR, row)
			}
		}
		sort.Slice(lowCTR, func(i, j int) bool {
			return lowCTR[i].Impressions > lowCTR[j].Impressions
		})

		fmt.Printf("\n=== PRIORITY 2: HIGH-IMPRESSION LOW-CTR PAGES (<1.5%% CTR) [%d found] ===\n", len(lowCTR))
		for i, r := range lowCTR {
			if i >= 20 {
				break
			}
			fmt.Printf("%2d. %-55s | Pos: %5.1f | Impr: %6.0f | Clicks: %4.0f | CTR: %4.2f%%\n",
				i+1, r.Key, r.Position, r.Impressions, r.Clicks, r.CTR)
		}
	}
}
