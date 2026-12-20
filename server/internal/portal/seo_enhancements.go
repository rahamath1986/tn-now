package portal

import (
	"encoding/json"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"

	"tn-now/server/internal/scraper"
)

type faqItem struct {
	Question string
	Answer   string
}

type hubListItem struct {
	Title string
	URL   string
}

type districtZone struct {
	RegionEN string
	RegionTA string
	Peers    []string
	FocusEN  string
	FocusTA  string
}

var thirdPartyBrandSuffixRe = regexp.MustCompile(`(?i)\s*[-|–—•]\s*(?:BBC News தமிழ்|BBC News|BBC|The Hindu|Dinamalar|தினமலர்|Puthiyathalaimurai|புதிய தலைமுறை|Maalai Malar|மாலை மலர்|News18(?:\s*Tamil\s*Nadu)?|Oneindia|Tamil Oneindia|Vikatan|விகடன்|Daily Thanthi|தினத்தந்தி|ABP Nadu|News7 Tamil|Polimer News|பாலிமர்|Sun News|சன் நியூஸ்|Dinamani|தினமணி|Kalaignar Seithigal|Thanthi TV).*$`)

// cleanHeadlineForSEO strips HTML entities/tags and trailing third-party publisher suffixes
// so article titles accurately reflect TN24's page content without duplicate brand suffixes.
func cleanHeadlineForSEO(raw string) string {
	cleaned := strings.TrimSpace(scraper.CleanHTML(raw))
	cleaned = thirdPartyBrandSuffixRe.ReplaceAllString(cleaned, "")
	cleaned = strings.TrimSpace(strings.TrimRight(cleaned, "|–—-•"))
	return strings.TrimSpace(cleaned)
}

// truncateCleanBoundary truncates text at or before maxRunes on a whitespace or punctuation boundary
// so SERP titles and meta descriptions never chop Tamil or English words in half.
func truncateCleanBoundary(text string, maxRunes int) string {
	text = strings.Join(strings.Fields(strings.TrimSpace(text)), " ")
	runes := []rune(text)
	if len(runes) <= maxRunes {
		return text
	}
	cut := maxRunes
	minCut := maxRunes - 24
	if minCut < 20 {
		minCut = 20
	}
	for i := maxRunes; i >= minCut; i-- {
		if unicode.IsSpace(runes[i]) || runes[i] == ',' || runes[i] == '.' || runes[i] == ';' || runes[i] == '—' || runes[i] == '–' {
			cut = i
			break
		}
	}
	trimmed := strings.TrimSpace(strings.TrimRight(string(runes[:cut]), ".,;:-–—"))
	return trimmed + "..."
}

// buildArticleTitleTag crafts a high-CTR, accurate <title> tag for an article page.
func buildArticleTitleTag(cleanTitle, district, category string) string {
	cleanTitleEscaped := html.EscapeString(cleanTitle)
	cleanRuneLen := len([]rune(cleanTitle))

	if district != "" && district != "Tamil Nadu" && !strings.Contains(strings.ToLower(cleanTitle), strings.ToLower(district)) {
		if cleanRuneLen <= 42 {
			return fmt.Sprintf("<title>%s – %s News | TN24</title>", cleanTitleEscaped, html.EscapeString(district))
		}
		return fmt.Sprintf("<title>%s – %s | TN24</title>", cleanTitleEscaped, html.EscapeString(district))
	}

	if category != "" && !strings.EqualFold(category, "News") && !strings.Contains(strings.ToLower(cleanTitle), strings.ToLower(category)) && cleanRuneLen <= 34 {
		return fmt.Sprintf("<title>%s – %s News | TN24 Tamil News</title>", cleanTitleEscaped, html.EscapeString(category))
	}
	if cleanRuneLen <= 42 {
		return fmt.Sprintf("<title>%s | TN24 Tamil News</title>", cleanTitleEscaped)
	}
	return fmt.Sprintf("<title>%s | TN24</title>", cleanTitleEscaped)
}

// buildArticleMetaDescription creates a compelling, non-repetitive SERP meta description (up to ~158 runes)
// that complements the headline rather than duplicating it verbatim.
func buildArticleMetaDescription(cleanTitle, rawCleanDesc, district, category, lang string) string {
	body := strings.Join(strings.Fields(strings.TrimSpace(rawCleanDesc)), " ")
	titleNorm := strings.TrimSpace(cleanTitle)

	// Strip verbatim leading headline repetition so Google SERP snippets deliver fresh context
	if titleNorm != "" && strings.HasPrefix(strings.ToLower(body), strings.ToLower(titleNorm)) {
		rest := strings.TrimSpace(body[len(titleNorm):])
		rest = strings.TrimSpace(strings.TrimLeft(rest, ".:;-–—|•"))
		if len([]rune(rest)) >= 45 {
			body = rest
		}
	}

	if district == "" {
		district = "Tamil Nadu"
	}
	if category == "" {
		category = "News"
	}
	taDist := districtTamilMap[district]
	if taDist == "" {
		taDist = "தமிழ்நாடு"
	}

	runes := []rune(body)
	isTamil := lang == "ta" || strings.ContainsAny(cleanTitle+body, "அஆஇஈஉஊஎஏஐஒஓஔகஙசஞடணதநபமயரலவழளறன")

	if len(runes) < 75 {
		if isTamil {
			if body != "" && !strings.EqualFold(body, titleNorm) {
				body = fmt.Sprintf("%s — %s மாவட்ட முக்கிய செய்திகள், முழு கள நிலவரம் மற்றும் உடனுக்குடன் தகவல்கள் TN24 தளத்தில்.", strings.TrimRight(body, "."), taDist)
			} else {
				body = fmt.Sprintf("%s — %s (%s) குறித்த முழுமையான கள நிலவரம், அதிகாரப்பூர்வ தகவல்கள் மற்றும் உடனுக்குடன் செய்திகள் TN24 தளத்தில்.", titleNorm, taDist, district)
			}
		} else {
			if body != "" && !strings.EqualFold(body, titleNorm) {
				body = fmt.Sprintf("%s — Verified %s %s updates, key facts, and live ground reporting on TN24.", strings.TrimRight(body, "."), district, strings.ToLower(category))
			} else {
				body = fmt.Sprintf("%s — Read verified %s %s coverage, key facts, and latest Tamil Nadu updates on TN24.", titleNorm, district, strings.ToLower(category))
			}
		}
	}

	return truncateCleanBoundary(body, 158)
}

func getDistrictZone(district string) districtZone {
	d := strings.ToLower(strings.TrimSpace(district))
	switch d {
	case "chennai", "chengalpattu", "kanchipuram", "tiruvallur", "vellore", "ranipet", "tirupathur", "tiruvannamalai":
		return districtZone{
			RegionEN: "Northern Tamil Nadu & Chennai Metropolitan Belt",
			RegionTA: "வட தமிழ்நாடு & சென்னை பெருநகர மண்டலம்",
			Peers:    []string{"Chennai", "Chengalpattu", "Kanchipuram", "Tiruvallur", "Vellore", "Ranipet", "Tiruvannamalai"},
			FocusEN:  "Greater Chennai Corporation (GCC) civic alerts, constituency updates (Kolathur, Chepauk, Tambaram, Avadi), Suburban & Metro Rail transport, NH-77 / IT corridor infrastructure, IMD rain bulletins, and TNEB power schedules",
			FocusTA:  "பெருநகர சென்னை மாநகராட்சி அறிவிப்புகள், கொளத்தூர்-தாம்பரம்-ஆவடி தொகுதி செய்திகள், மெட்ரோ & புறநகர் ரயில், தேசிய நெடுஞ்சாலை NH-77, வானிலை எச்சரிக்கை மற்றும் மின்தடை அறிவிப்புகள்",
		}
	case "coimbatore", "tiruppur", "erode", "salem", "namakkal", "nilgiris", "dharmapuri", "krishnagiri", "karur":
		return districtZone{
			RegionEN: "Western Tamil Nadu (Kongu Industrial & Highland Belt)",
			RegionTA: "மேற்கு தமிழ்நாடு (கொங்கு மண்டலம்)",
			Peers:    []string{"Coimbatore", "Tiruppur", "Erode", "Salem", "Namakkal", "Karur", "Krishnagiri", "Nilgiris"},
			FocusEN:  "Kongu MSME & textile exports, Hosur EV/industrial corridor & NH-77 updates, Mettur/Bhavani dam water levels, agricultural & poultry market prices, TNEB power schedules, and collectorate notifications",
			FocusTA:  "கொங்கு தொழில்துறை, திருப்பூர்-கரூர் ஜவுளி ஏற்றுமதி, ஓசூர் தொழில் பூங்கா & NH-77 நெடுஞ்சாலை, மேட்டூர் அணை நீர்மட்டம், நாமக்கல்-சேலம் சந்தை விலை மற்றும் மாவட்ட ஆட்சியர் அறிவிப்புகள்",
		}
	case "tiruchirappalli", "trichy", "thanjavur", "tiruvarur", "nagapattinam", "mayiladuthurai", "ariyalur", "perambalur", "pudukkottai", "cuddalore", "villupuram", "viluppuram", "kallakurichi":
		return districtZone{
			RegionEN: "Central Tamil Nadu & Cauvery Delta Belt",
			RegionTA: "மத்திய தமிழ்நாடு & காவிரி டெல்டா மண்டலம்",
			Peers:    []string{"Tiruchirappalli", "Thanjavur", "Pudukkottai", "Cuddalore", "Villupuram", "Kallakurichi", "Mayiladuthurai", "Nagapattinam"},
			FocusEN:  "Cauvery delta paddy & irrigation updates, state welfare scheme rollouts, temple & heritage festivals, coastal weather warnings, TNPSC/education notices, and civic projects",
			FocusTA:  "காவிரி டெல்டா பாசன நிலவரம், தமிழக அரசின் நலத்திட்டங்கள், கோயில் திருவிழாக்கள், கடலோர வானிலை எச்சரிக்கை மற்றும் மாவட்ட முக்கிய செய்திகள் இன்று",
		}
	default:
		// Madurai, Dindigul, Theni, Virudhunagar, Sivagangai, Ramanathapuram, Tirunelveli, Thoothukudi, Tenkasi, Kanyakumari
		return districtZone{
			RegionEN: "Southern Tamil Nadu (Vaigai, Tamirabarani & Coastal Belt)",
			RegionTA: "தென் தமிழ்நாடு (வைகை, தாமிரபரணி & கடலோர மண்டலம்)",
			Peers:    []string{"Madurai", "Tirunelveli", "Thoothukudi", "Kanyakumari", "Dindigul", "Virudhunagar", "Tenkasi", "Ramanathapuram"},
			FocusEN:  "Madras High Court Madurai Bench updates, Meenakshi Amman & southern temple festivals, Thoothukudi port & industrial corridor, Vaigai/Papanasam dam levels, bullion & mandi rates, and live district alerts",
			FocusTA:  "மதுரை உயர்நீதிமன்ற கிளை செய்திகள், மீனாட்சி அம்மன் கோயில் & திருவிழாக்கள், தூத்துக்குடி துறைமுகம், வைகை/பாபநாசம் அணை நிலவரம் மற்றும் இன்றைய மாவட்ட நேரலை செய்திகள்",
		}
	}
}

// buildDistrictTitleAndDesc produces CTR-optimized, content-accurate <title> and <meta description> for all 38 districts.
// Preserves "<District> News Today – Latest <District> Tamil News" for search ranking consistency.
func buildDistrictTitleAndDesc(district, taName string) (string, string) {
	if taName == "" {
		taName = districtTamilMap[district]
	}
	if taName == "" {
		taName = district
	}
	title := fmt.Sprintf("%s News Today – Latest %s Tamil News Live (%s) | TN24",
		html.EscapeString(district), html.EscapeString(district), html.EscapeString(taName))
	desc := fmt.Sprintf("%s News Today Live (%s மாவட்ட செய்திகள் இன்று): Verified %s Tamil news on local politics, weather & power alerts, crime, education & civic updates 24x7 on TN24.",
		district, taName, district)
	return title, desc
}

type categorySEOProfile struct {
	SubtitleHook string
	MetaDesc     string
	OverviewEN   string
	OverviewTA   string
	Keywords     []string
	FAQs         []faqItem
}

func getCategorySEOProfile(category, taName, slug string) categorySEOProfile {
	switch strings.ToLower(strings.TrimSpace(category)) {
	case "politics":
		return categorySEOProfile{
			SubtitleHook: "Live Assembly, Governance & Party Updates",
			MetaDesc:     "Tamil Nadu Politics News (தமிழக அரசியல் செய்திகள்): Breaking updates on TN Govt schemes, CM announcements, Assembly debates, DMK, AIADMK, TVK, BJP & 38-district political developments on TN24.",
			OverviewEN:   "Comprehensive coverage of Tamil Nadu Secretariat policy announcements, Legislative Assembly sessions, welfare schemes, cabinet decisions, municipal governance, and constituency-level political developments across all 38 districts.",
			OverviewTA:   "தமிழ்நாடு தலைமைச் செயலக அறிவிப்புகள், சட்டமன்ற விவாதங்கள், அரசின் புதிய நலத்திட்டங்கள், தேர்தல் கள நிலவரம் மற்றும் அனைத்து அரசியல் கட்சிகளின் முக்கிய நிகழ்வுகள் உடனுக்குடன்.",
			Keywords:     []string{"Tamil Nadu politics news", "தமிழக அரசியல் செய்திகள்", "TN government schemes", "Tamil Nadu Assembly updates", "Chennai political news"},
			FAQs: []faqItem{
				{
					Question: "Where can I read verified Tamil Nadu politics and government scheme news in Tamil?",
					Answer:   "TN24 (/category/politics) publishes verified, non-partisan coverage of Tamil Nadu Legislative Assembly sessions, Chief Minister announcements, new welfare schemes, and party updates in Tamil and English 24x7.",
				},
				{
					Question: "Does TN24 cover district-level political updates across all 38 Tamil Nadu districts?",
					Answer:   "Yes. Alongside Secretariat and Chennai headquarters reporting, TN24 tracks local body meetings, district collectorate announcements, and constituency developments from Coimbatore, Madurai, Trichy, Salem, Tirunelveli, and every Tamil Nadu district.",
				},
				{
					Question: "How does TN24 fact-check political statements and government notifications?",
					Answer:   "Every political report and government order (G.O.) summary on TN24 is cross-checked against official DIPR press releases, legislative records, or primary on-record statements before publication.",
				},
			},
		}
	case "sports":
		return categorySEOProfile{
			SubtitleHook: "Cricket, IPL, CSK & TN Athletics Live",
			MetaDesc:     "Tamil Nadu Sports News (விளையாட்டு செய்திகள்): Latest Tamil cricket news, IPL & CSK updates, TNPL, CM Trophy, chess, kabaddi, football & state athlete achievements live on TN24.",
			OverviewEN:   "Live Tamil sports desk covering Indian cricket, IPL & Chennai Super Kings (CSK), TNPL, Ranji & Duleep Trophy, Tamil Nadu chess grandmasters, Pro Kabaddi, athletics, and inter-district CM Trophy championships.",
			OverviewTA:   "இந்திய கிரிக்கெட், ஐபிஎல் (IPL), சென்னை சூப்பர் கிங்ஸ் (CSK), டிஎன்பிஎல், செஸ், கபடி, கால்பந்து மற்றும் தமிழ்நாடு முதலமைச்சர் கோப்பை விளையாட்டுப் போட்டிகளின் உடனுக்குடன் செய்திகள்.",
			Keywords:     []string{"Tamil sports news", "விளையாட்டு செய்திகள்", "cricket news in Tamil", "CSK IPL news Tamil", "Tamil Nadu athletics"},
			FAQs: []faqItem{
				{
					Question: "What sports topics are covered on TN24 Tamil Sports Desk?",
					Answer:   "TN24 Sports (/category/sports) covers international and domestic cricket, IPL and CSK updates, TNPL, chess, kabaddi, hockey, football, and Tamil Nadu state school/university and CM Trophy tournaments in Tamil and English.",
				},
				{
					Question: "Can I read live cricket and IPL updates in Tamil on TN24?",
					Answer:   "Yes, match previews, squad announcements, post-match analysis, and Tamil Nadu player spotlights are published in clear journalistic Tamil (தமிழ்) and English throughout the day.",
				},
				{
					Question: "How can local sports organizers share Tamil Nadu district tournament news?",
					Answer:   "Verified contributors and district sports reporters can submit tournament results and athlete achievements through TN24's User Corner (/submit) for editorial verification and publication.",
				},
			},
		}
	case "business":
		return categorySEOProfile{
			SubtitleHook: "Today Gold Rate, Markets & MSME Economy",
			MetaDesc:     "Tamil Nadu Business News (வணிகம் & தங்கம் விலை): Today 22K & 24K gold rate in Chennai & Madurai, silver prices, Sensex/Nifty, MSME, industrial investments & agri market news on TN24.",
			OverviewEN:   "Daily tracking of Chennai, Coimbatore, and Madurai 22K/24K gold and silver rates, INR forex benchmarks, SIPCOT & industrial corridor investments, MSME exports, startup funding, and agricultural commodity trends.",
			OverviewTA:   "சென்னை, மதுரை, கோவை 22 காரட் மற்றும் 24 காரட் ஆபரணத் தங்கம் & வெள்ளி விலை நிலவரம், பங்குச்சந்தை, சிறு-குறு தொழில்கள் (MSME), தொழில் முதலீடுகள் மற்றும் பொருளாதாரச் செய்திகள்.",
			Keywords:     []string{"Chennai gold rate today Tamil", "தமிழ்நாடு வணிக செய்திகள்", "today gold price Madurai", "Tamil Nadu economy MSME news", "silver rate Tamil Nadu"},
			FAQs: []faqItem{
				{
					Question: "Where can I check today's 22K and 24K gold and silver rates in Tamil Nadu?",
					Answer:   "TN24 features a live Gold (22K sovereign & 24K), Silver, and Currency-to-INR calculator right on the portal alongside daily Tamil business reports at www.tn24.in/category/business.",
				},
				{
					Question: "What industrial and economic sectors in Tamil Nadu does TN24 Business cover?",
					Answer:   "We cover Tamil Nadu's automotive & EV corridors, Tiruppur/Coimbatore textiles, IT & GCC investments, banking/RBI updates affecting consumers, and regional agricultural commodity markets.",
				},
				{
					Question: "Are TN24 business and market stories available in Tamil?",
					Answer:   "Yes, financial updates, gold/silver price changes, tax/GST updates, and MSME schemes are explained in accessible Tamil and English for everyday readers and business owners.",
				},
			},
		}
	case "entertainment":
		return categorySEOProfile{
			SubtitleHook: "Kollywood Movies, Reviews & OTT Updates",
			MetaDesc:     "Tamil Cinema News (தமிழ் சினிமா செய்திகள்): Latest Kollywood movie updates, new theatrical & OTT releases, box office reports, music launches & cultural news on TN24.",
			OverviewEN:   "Verified Kollywood & Tamil entertainment coverage: new Tamil film announcements, theatrical release schedules, South Indian OTT premieres, music & trailer launches, box office milestones, and Tamil cultural arts.",
			OverviewTA:   "தமிழ் சினிமா (கோலிவுட்) புதிய திரைப்பட அறிவிப்புகள், திரையரங்கு மற்றும் ஓடிடி (OTT) வெளியீடுகள், இசை வெளியீடு, வசூல் நிலவரம் மற்றும் கலைத் துறைச் செய்திகள்.",
			Keywords:     []string{"Tamil cinema news", "தமிழ் சினிமா செய்திகள்", "Kollywood latest updates", "new Tamil movies OTT", "Tamil film box office"},
			FAQs: []faqItem{
				{
					Question: "What Tamil cinema and entertainment updates does TN24 publish?",
					Answer:   "TN24 Entertainment (/category/entertainment) covers official Kollywood film announcements, theatrical and OTT release dates, box office reports, music launches, and classical Tamil cultural events without unverified gossip.",
				},
				{
					Question: "Does TN24 cover weekly Tamil OTT and theatrical releases?",
					Answer:   "Yes, our entertainment desk highlights upcoming Friday theatrical releases and major Tamil dub/original premieres across streaming platforms.",
				},
				{
					Question: "Is TN24 cinema coverage written in Tamil?",
					Answer:   "Yes, Kollywood news and cultural features are published primarily in clean Unicode Tamil alongside bilingual highlights.",
				},
			},
		}
	case "technical":
		return categorySEOProfile{
			SubtitleHook: "AI, ISRO, Digital India & Tech Updates",
			MetaDesc:     "Tamil Tech News (தொழில்நுட்ப செய்திகள்): Latest AI breakthroughs, ISRO space missions, smartphones, cybersecurity alerts, IT jobs & Tamil Nadu startup news in Tamil on TN24.",
			OverviewEN:   "Accessible Tamil & English reporting on Artificial Intelligence (AI), ISRO space launches from Sriharikota & Kulasekarapattinam, cybersecurity & UPI safety alerts, consumer gadgets, and Tamil Nadu's IT/GCC ecosystem.",
			OverviewTA:   "செயற்கை நுண்ணறிவு (AI), இஸ்ரோ (ISRO) விண்வெளித் திட்டங்கள், சைபர் பாதுகாப்பு எச்சரிக்கைகள், புதிய ஸ்மார்ட்போன் & கேட்ஜெட் அறிமுகங்கள் மற்றும் தமிழக ஐடி துறைச் செய்திகள் எளிய தமிழில்.",
			Keywords:     []string{"Tamil tech news", "தொழில்நுட்ப செய்திகள் தமிழ்", "ISRO news in Tamil", "AI technology news Tamil", "cyber security alerts Tamil"},
			FAQs: []faqItem{
				{
					Question: "What technology topics does TN24 cover in Tamil?",
					Answer:   "TN24 Technical (/category/technical) explains AI tools, ISRO space missions (including Tamil Nadu's Kulasekarapattinam spaceport), mobile/telecom updates, and digital/UPI fraud prevention tips in clear Tamil and English.",
				},
				{
					Question: "Does TN24 cover Tamil Nadu IT parks and startup announcements?",
					Answer:   "Yes, we track TIDEL Park expansions across tier-2 Tamil Nadu cities, GCC openings, electronics manufacturing, and state digital skill initiatives.",
				},
				{
					Question: "How often is technology news updated on TN24?",
					Answer:   "Tech, science, and digital consumer alerts are updated daily as major product launches, policy changes, or cybersecurity advisories occur.",
				},
			},
		}
	case "crime":
		return categorySEOProfile{
			SubtitleHook: "Law, Police Advisories & Court Updates",
			MetaDesc:     "Tamil Nadu Crime & Law News (குற்றம் & சட்டச் செய்திகள்): Verified TN Police advisories, cybercrime alerts, Madras High Court rulings & public safety updates across 38 districts on TN24.",
			OverviewEN:   "Responsible, fact-verified reporting on Tamil Nadu Police press briefings, cybercrime & financial fraud advisories, Madras High Court (Chennai & Madurai Bench) orders, traffic enforcement, and public safety alerts.",
			OverviewTA:   "தமிழ்நாடு காவல்துறை அதிகாரப்பூர்வ அறிவிப்புகள், சைபர் கிரைம் விழிப்புணர்வு எச்சரிக்கைகள், சென்னை உயர்நீதிமன்ற மற்றும் மதுரை கிளைத் தீர்ப்புகள் மற்றும் பொதுப் பாதுகாப்புச் செய்திகள்.",
			Keywords:     []string{"Tamil Nadu police news", "சைபர் கிரைம் எச்சரிக்கை", "Madras High Court news Tamil", "TN public safety updates"},
			FAQs: []faqItem{
				{
					Question: "What editorial standards does TN24 follow for crime and legal reporting?",
					Answer:   "TN24 strictly follows Indian law and our Editorial Policy (/editorial): reports rely on official police briefings and court records, protect victim privacy, and avoid sensationalism.",
				},
				{
					Question: "Does TN24 publish Madras High Court and Madurai Bench updates?",
					Answer:   "Yes, public-interest orders and legal developments from both the Principal Seat in Chennai and the Madurai Bench of the Madras High Court are covered regularly.",
				},
				{
					Question: "Where can readers find cybercrime safety warnings in Tamil?",
					Answer:   "Official cybercrime helpline (1930) alerts and online scam warnings issued by Tamil Nadu Police are highlighted under /category/crime to keep citizens informed.",
				},
			},
		}
	case "civic":
		return categorySEOProfile{
			SubtitleHook: "TNPSC, Govt Jobs, Education & Public Welfare",
			MetaDesc:     "Tamil Nadu Civic, TNPSC & Public Updates (அரசு வேலை & பொதுநலச் செய்திகள்): TNPSC exam notifications, school/college holiday alerts, TNEB power cuts, transport & welfare schemes on TN24.",
			OverviewEN:   "Essential citizen-service journalism: TNPSC & TRB government job notifications, school/university exam & rain holiday announcements, TANGEDCO/TNEB maintenance schedules, ration/PDS updates, and public transport notices.",
			OverviewTA:   "டிஎன்பிஎஸ்சி (TNPSC) மற்றும் தமிழக அரசு வேலைவாய்ப்பு அறிவிப்புகள், பள்ளி-கல்லூரி விடுமுறை & தேர்வுத் தகவல்கள், மின்சார வாரிய (TNEB) அறிவிப்புகள், போக்குவரத்து மற்றும் மக்கள் நலத் திட்டங்கள்.",
			Keywords:     []string{"TNPSC latest news Tamil", "தமிழக அரசு வேலைவாய்ப்பு", "Tamil Nadu school holiday news", "TNEB power cut update", "TN welfare schemes"},
			FAQs: []faqItem{
				{
					Question: "Where can I find TNPSC notifications and Tamil Nadu government job updates?",
					Answer:   "TN24 Civic (/category/civic) tracks official TNPSC Group exam schedules, TRB/MRB recruitments, hall ticket releases, and district employment camp announcements in Tamil and English.",
				},
				{
					Question: "Does TN24 report district collector school holiday and weather advisories?",
					Answer:   "Yes, verified collectorate orders on rain holidays, local festival holidays, water supply schedules, and special bus services are published promptly with district attribution.",
				},
				{
					Question: "How can citizens highlight local civic issues in their Tamil Nadu district?",
					Answer:   "Residents can submit verified local civic reports with photos via TN24's User Corner (/submit); our editorial desk reviews submissions before publishing.",
				},
			},
		}
	case "events":
		return categorySEOProfile{
			SubtitleHook: "Summits, Conferences & District Calendar",
			MetaDesc:     "Tamil Nadu Events & Summits 2026 (தமிழ்நாடு மாநாடுகள் & நிகழ்வுகள்): Upcoming Chennai, Coimbatore, Madurai & Trichy trade expos, cultural book fairs, agri-tech summits & sports championships on TN24.",
			OverviewEN:   "Official calendar and coverage of major Tamil Nadu state summits, CODISSIA & Chennai Trade Centre industrial expos, international book fairs, CM Trophy championships, and cultural festivals across 38 districts.",
			OverviewTA:   "தமிழ்நாடு அரசின் உலக முதலீட்டாளர்கள் மாநாடு, வேளாண் கண்காட்சி, புத்தகத் திருவிழா, முதலமைச்சர் கோப்பை விளையாட்டுப் போட்டிகள் மற்றும் 38 மாவட்ட முக்கிய நிகழ்வுகளின் பட்டியல்.",
			Keywords:     []string{"Tamil Nadu events this week", "Chennai trade centre expo", "Coimbatore CODISSIA events", "தமிழ்நாடு மாநாடுகள்"},
			FAQs: []faqItem{
				{
					Question: "Where can I find upcoming free and public events across Tamil Nadu?",
					Answer:   "TN24 Events (/category/events) lists upcoming state conferences, industrial expos, book fairs, cultural conclave dates, and venues across Chennai, Coimbatore, Madurai, Trichy, Salem, and Thanjavur.",
				},
				{
					Question: "Can event organizers submit local Tamil Nadu community events to TN24?",
					Answer:   "Yes, verified organizers can share district cultural, educational, or civic event announcements via TN24 User Corner (/submit) for editorial review.",
				},
			},
		}
	default: // "News"
		return categorySEOProfile{
			SubtitleHook: "Breaking Statewide & 38-District Headlines",
			MetaDesc:     "Tamil Nadu News Today (தமிழ்நாடு முக்கிய செய்திகள்): Live 24x7 breaking news in Tamil & English across all 38 districts — weather, governance, civic alerts & top headlines on TN24.",
			OverviewEN:   "Round-the-clock Tamil Nadu general news desk curating verified breaking headlines, IMD Chennai weather & monsoon bulletins, inter-district updates, health & education notices, and statewide public-interest stories.",
			OverviewTA:   "தமிழ்நாட்டின் 38 மாவட்டங்களிலிருந்தும் உடனுக்குடன் சரிபார்க்கப்பட்ட முக்கியச் செய்திகள், வானிலை ஆய்வு மைய அறிவிப்புகள், அரசுச் செய்திகள் மற்றும் அன்றாட நிகழ்வுகளின் நேரடித் தொகுப்பு.",
			Keywords:     []string{"Tamil Nadu news today", "இன்றைய தமிழ் செய்திகள்", "today news in Tamil", "TN24 breaking news", "38 districts Tamil news"},
			FAQs: []faqItem{
				{
					Question: "How frequently is Tamil Nadu breaking news updated on TN24?",
					Answer:   "TN24 (/category/news) updates round the clock 24x7, curating and verifying breaking developments from all 38 districts of Tamil Nadu in Unicode Tamil and English.",
				},
				{
					Question: "Can I filter TN24 news by my own Tamil Nadu district?",
					Answer:   "Yes. You can visit dedicated hub pages for any of the 38 Tamil Nadu districts (such as /district/chennai, /district/madurai, /district/coimbatore, /district/tiruchirappalli, or /district/salem) from the Districts menu.",
				},
				{
					Question: "Does TN24 offer an RSS feed for Tamil Nadu news?",
					Answer:   "Yes, readers and news aggregators can subscribe to TN24's live RSS 2.0 feed at https://www.tn24.in/rss.xml.",
				},
			},
		}
	}
}

// buildCategoryTitleAndDesc produces Mobile-SERP-sized (~64-68 chars), high-CTR <title> and <meta description> for category hubs.
// Preserves "Tamil Nadu <Category> News – Latest <Category> News" prefix for ranking continuity while keeping hooks visible without truncation.
func buildCategoryTitleAndDesc(category, taName, slug string) (string, string) {
	prof := getCategorySEOProfile(category, taName, slug)
	shortHook := "Live 24x7"
	switch strings.ToLower(strings.TrimSpace(category)) {
	case "politics":
		shortHook = "Govt & Assembly"
	case "business":
		shortHook = "Gold Rate & Market"
	case "technical":
		shortHook = "AI, ISRO & Tech"
	case "sports":
		shortHook = "IPL & Cricket"
	case "entertainment":
		shortHook = "Kollywood Cinema"
	case "civic":
		shortHook = "TNPSC & Govt Jobs"
	case "crime":
		shortHook = "Police & Courts"
	case "events":
		shortHook = "Summits & Expos"
	}
	title := fmt.Sprintf("Tamil Nadu %s News – Latest %s News, %s | TN24",
		html.EscapeString(category), html.EscapeString(category), html.EscapeString(shortHook))
	return title, prof.MetaDesc
}

func buildDistrictFAQItems(district, taName, slug string) []faqItem {
	zone := getDistrictZone(district)
	if taName == "" {
		taName = district
	}
	return []faqItem{
		{
			Question: fmt.Sprintf("Where can I read the latest %s news today in Tamil (%s செய்திகள்)?", district, taName),
			Answer:   fmt.Sprintf("TN24 publishes verified %s district news (%s மாவட்ட செய்திகள்) 24x7 at https://www.tn24.in/district/%s, covering %s.", district, taName, slug, zone.FocusEN),
		},
		{
			Question: fmt.Sprintf("What local topics from %s district are covered on TN24?", district),
			Answer:   fmt.Sprintf("Our %s desk covers collectorate & municipal announcements, %s, school/college alerts, police & traffic advisories, and local community events across %s.", district, zone.FocusEN, zone.RegionEN),
		},
		{
			Question: fmt.Sprintf("Is %s news available in both Tamil and English on TN24?", district),
			Answer:   fmt.Sprintf("Yes. TN24 provides bilingual coverage in authentic Unicode Tamil (தமிழ்) and English so residents across %s (%s) and the global Tamil diaspora can follow local updates easily.", district, taName),
		},
		{
			Question: fmt.Sprintf("How can %s residents submit local news or civic updates to TN24?", district),
			Answer:   fmt.Sprintf("Verified citizens and local reporters in %s can submit ground reports and photos through TN24 User Corner (https://www.tn24.in/submit). Every submission undergoes editorial verification before publication.", district),
		},
	}
}

func buildHomepageFAQItems() []faqItem {
	return []faqItem{
		{
			Question: "What is TN24 (TN 24 News — www.tn24.in) and how does it differ from RTO TN-24?",
			Answer:   "TN24 (www.tn24.in) is Tamil Nadu's independent 24x7 digital news portal covering all 38 districts in Tamil (தமிழ் செய்திகள்) and English. (Note: If you are looking for vehicle registration code TN-24, it belongs to Krishnagiri RTO — read latest Krishnagiri & Hosur updates at /district/krishnagiri).",
		},
		{
			Question: "How do I read today's live district Tamil news for Chennai, Coimbatore, Madurai, Karur, or Tirunelveli?",
			Answer:   "Use the Districts (மாவட்டங்கள்) menu or the 38-District Directory below to open live district feeds such as /district/chennai, /district/coimbatore, /district/madurai, /district/tirunelveli, /district/karur, /district/namakkal, and /district/pudukkottai.",
		},
		{
			Question: "Where can I check Tamil Nadu gold rates, TNPSC job alerts, and TNEB power-cut updates on TN24?",
			Answer:   "Visit /category/business for daily 22K & 24K gold/silver rates (plus our live calculator on the homepage), /category/civic for TNPSC notifications, school holiday & TNEB alerts, and /category/politics for Tamil Nadu government welfare schemes.",
		},
		{
			Question: "Can readers submit local Tamil Nadu news or public grievances on TN24?",
			Answer:   "Yes. Through TN24 User Corner (/user-corner and /submit), community contributors from any of Tamil Nadu's 38 districts can submit local reports and photos for editorial verification and publication.",
		},
	}
}

func marshalFAQSchemaJSON(faqs []faqItem) string {
	entities := make([]map[string]interface{}, 0, len(faqs))
	for _, f := range faqs {
		entities = append(entities, map[string]interface{}{
			"@type": "Question",
			"name":  f.Question,
			"acceptedAnswer": map[string]string{
				"@type": "Answer",
				"text":  f.Answer,
			},
		})
	}
	b, _ := json.Marshal(map[string]interface{}{
		"@context":   "https://schema.org",
		"@type":      "FAQPage",
		"mainEntity": entities,
	})
	return string(b)
}

// renderVisibleFAQSection renders accessible, user-visible <details>/<summary> FAQs in HTML
// so visible page content strictly matches the FAQPage JSON-LD structured data per Google guidelines.
func renderVisibleFAQSection(heading string, faqs []faqItem, darkTheme bool) string {
	if len(faqs) == 0 {
		return ""
	}
	cardBg := "#ffffff"
	borderCol := "#e2e8f0"
	qCol := "#0f172a"
	aCol := "#475569"
	headCol := "#0f172a"
	if darkTheme {
		cardBg = "#0d1829"
		borderCol = "#1e293b"
		qCol = "#f1f5f9"
		aCol = "#94a3b8"
		headCol = "#f8fafc"
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf(`<div class="seo-visible-faqs" style="margin-top:26px;padding-top:20px;border-top:1px solid %s;">`, borderCol))
	sb.WriteString(fmt.Sprintf(`<h2 style="font-size:1.15rem;font-weight:800;color:%s;margin:0 0 12px;">❓ %s</h2>`, headCol, html.EscapeString(heading)))
	sb.WriteString(`<div style="display:flex;flex-direction:column;gap:10px;">`)
	for i, f := range faqs {
		openAttr := ""
		if i == 0 {
			openAttr = " open"
		}
		sb.WriteString(fmt.Sprintf(
			`<details%s style="background:%s;border:1px solid %s;border-radius:8px;padding:12px 16px;">`+
				`<summary style="cursor:pointer;font-weight:700;font-size:0.94rem;color:%s;line-height:1.45;">%s</summary>`+
				`<p style="margin:8px 0 0;font-size:0.88rem;color:%s;line-height:1.65;">%s</p>`+
				`</details>`,
			openAttr, cardBg, borderCol, qCol, html.EscapeString(f.Question), aCol, html.EscapeString(f.Answer),
		))
	}
	sb.WriteString(`</div></div>`)
	return sb.String()
}

// buildCollectionItemListJSONLD generates CollectionPage + ItemList JSON-LD for hub pages.
func buildCollectionItemListJSONLD(pageURL, pageName, pageDesc string, items []hubListItem) string {
	listElements := make([]map[string]interface{}, 0, len(items))
	for idx, it := range items {
		if it.URL == "" || it.Title == "" {
			continue
		}
		fullURL := it.URL
		if strings.HasPrefix(fullURL, "/") {
			fullURL = "https://www.tn24.in" + fullURL
		}
		listElements = append(listElements, map[string]interface{}{
			"@type":    "ListItem",
			"position": idx + 1,
			"url":      fullURL,
			"name":     it.Title,
		})
	}
	schema := map[string]interface{}{
		"@context":    "https://schema.org",
		"@type":       "CollectionPage",
		"@id":         pageURL + "#collection",
		"url":         pageURL,
		"name":        pageName,
		"description": pageDesc,
		"isPartOf": map[string]string{
			"@id": "https://www.tn24.in/#website",
		},
	}
	if len(listElements) > 0 {
		schema["mainEntity"] = map[string]interface{}{
			"@type":           "ItemList",
			"numberOfItems":   len(listElements),
			"itemListOrder":   "https://schema.org/ItemListOrderDescending",
			"itemListElement": listElements,
		}
	}
	b, _ := json.Marshal(schema)
	return string(b)
}

// buildDynamicArticleKeywords builds accurate, article-specific Schema.org keywords combining
// district, Tamil district name, category, Tamil category name, and core Tamil Nadu news terms.
func buildDynamicArticleKeywords(cleanTitle, district, category string) []string {
	seen := make(map[string]bool)
	var out []string
	add := func(k string) {
		k = strings.TrimSpace(k)
		if k == "" {
			return
		}
		low := strings.ToLower(k)
		if !seen[low] {
			seen[low] = true
			out = append(out, k)
		}
	}

	if district != "" && district != "Tamil Nadu" {
		add(district + " news")
		add(district + " news today")
		if taDist := districtTamilMap[district]; taDist != "" {
			add(taDist + " செய்திகள்")
		}
	}
	if category != "" {
		add("Tamil Nadu " + strings.ToLower(category) + " news")
		if taCat := categoryTamilMap[strings.ToLower(category)]; taCat != "" {
			add(taCat)
		}
	}
	for _, base := range []string{
		"tamil nadu news", "தமிழ் செய்திகள்", "today news in tamil",
		"latest tamil news", "tn 24", "TN24 News",
	} {
		add(base)
	}
	return out
}

// renderDistrictOverviewAndInternalLinks renders regional context and dense regional + category internal links
// to push positions 8–20 district queries onto Page 1.
func renderDistrictOverviewAndInternalLinks(district, taName string) string {
	zone := getDistrictZone(district)
	if taName == "" {
		taName = district
	}

	// Build peer links ensuring Chennai + Madurai + Coimbatore + regional peers are always cross-linked
	var peerAnchors []string
	added := make(map[string]bool)
	addDistrictLink := func(dName, label string) {
		slug := districtToSlug(dName)
		if slug == "" || strings.EqualFold(dName, district) || added[slug] {
			return
		}
		added[slug] = true
		peerAnchors = append(peerAnchors, fmt.Sprintf(`<a href="/district/%s" style="color:#38bdf8;text-decoration:none;">%s</a>`, slug, html.EscapeString(label)))
	}

	// Guarantee major hub links (including "Latest Chennai News" expected by tests & crawlers)
	addDistrictLink("Chennai", "Latest Chennai News")
	for _, peer := range zone.Peers {
		taPeer := districtTamilMap[peer]
		lbl := peer + " News Today"
		if taPeer != "" {
			lbl = fmt.Sprintf("%s News (%s)", peer, taPeer)
		}
		if strings.EqualFold(peer, "Chennai") {
			lbl = "Latest Chennai News"
		}
		addDistrictLink(peer, lbl)
	}
	addDistrictLink("Coimbatore", "Coimbatore News Today")
	addDistrictLink("Madurai", "Madurai News Today")
	addDistrictLink("Tiruchirappalli", "Trichy News Today")
	addDistrictLink("Salem", "Salem News Today")

	cats := []struct{ slug, label string }{
		{"news", "Breaking News (முக்கிய செய்திகள்)"},
		{"politics", "Politics (அரசியல்)"},
		{"civic", "TNPSC & Civic (அரசு வேலை & நலம்)"},
		{"business", "Gold Rate & Business (வணிகம்)"},
		{"sports", "Sports (விளையாட்டு)"},
		{"entertainment", "Cinema (சினிமா)"},
		{"technical", "Tech & AI (தொழில்நுட்பம்)"},
		{"crime", "Crime & Law (குற்றம் & சட்டம்)"},
	}
	var catLinks []string
	for _, c := range cats {
		catLinks = append(catLinks, fmt.Sprintf(`<a href="/category/%s" style="color:#cbd5e1;background:#111e30;border:1px solid #1e2d42;padding:4px 10px;border-radius:14px;text-decoration:none;">%s</a>`, c.slug, html.EscapeString(c.label)))
	}

	return fmt.Sprintf(`
    <div style="margin-bottom:18px;padding:14px 16px;background:#0d1829;border-left:3px solid #38bdf8;border-radius:6px;font-size:0.88rem;line-height:1.65;color:#cbd5e1;">
      <strong style="color:#f8fafc;">%s (%s) — %s:</strong>
      <span>%s மாவட்டத்தின் %s குறித்த சரிபார்க்கப்பட்ட நேரடிச் செய்திகள். Verified %s coverage including %s.</span>
    </div>
    <div style="margin-bottom:14px;padding:12px 16px;background:#0d1421;border:1px solid #1a2540;border-radius:6px;display:flex;flex-wrap:wrap;gap:12px;font-size:0.82rem;">
      <span style="font-weight:700;color:#ef4444;">📍 தொடர்புடைய மாவட்டங்கள் (%s):</span>
      %s
    </div>
    <div style="margin-bottom:20px;display:flex;flex-wrap:wrap;gap:8px;align-items:center;font-size:0.78rem;">
      <span style="font-weight:700;color:#94a3b8;">🗂️ செய்திப் பிரிவுகள்:</span>
      %s
    </div>`,
		html.EscapeString(district), html.EscapeString(taName), html.EscapeString(zone.RegionEN),
		html.EscapeString(taName), html.EscapeString(zone.FocusTA),
		html.EscapeString(district), html.EscapeString(zone.FocusEN),
		html.EscapeString(zone.RegionTA),
		strings.Join(peerAnchors, "\n      "),
		strings.Join(catLinks, "\n      "),
	)
}

// renderCategoryOverviewAndInternalLinks renders topic-comprehensive context and district + category cross-links.
func renderCategoryOverviewAndInternalLinks(category, taName, slug string) string {
	prof := getCategorySEOProfile(category, taName, slug)

	allCats := []struct{ slug, label string }{
		{"news", "Tamil Nadu Latest News"},
		{"politics", "Tamil Nadu Politics News"},
		{"civic", "TNPSC & Civic Welfare News"},
		{"business", "Tamil Business & Gold Rate News"},
		{"sports", "Tamil Sports & Cricket News"},
		{"entertainment", "Tamil Cinema & Kollywood News"},
		{"technical", "Tamil Tech, AI & ISRO News"},
		{"crime", "Tamil Nadu Crime & Legal News"},
	}
	var catLinks []string
	for _, c := range allCats {
		if strings.EqualFold(c.slug, slug) {
			continue
		}
		catLinks = append(catLinks, fmt.Sprintf(`<a href="/category/%s" style="color:#38bdf8;text-decoration:none;">%s</a>`, c.slug, html.EscapeString(c.label)))
	}

	topDistricts := []struct{ slug, name, ta string }{
		{"chennai", "Chennai", "சென்னை"},
		{"coimbatore", "Coimbatore", "கோவை"},
		{"madurai", "Madurai", "மதுரை"},
		{"tiruchirappalli", "Trichy", "திருச்சி"},
		{"salem", "Salem", "சேலம்"},
		{"tirunelveli", "Tirunelveli", "நெல்லை"},
		{"erode", "Erode", "ஈரோடு"},
		{"vellore", "Vellore", "வேலூர்"},
		{"thanjavur", "Thanjavur", "தஞ்சாவூர்"},
		{"tiruppur", "Tiruppur", "திருப்பூர்"},
		{"thoothukudi", "Thoothukudi", "தூத்துக்குடி"},
		{"kanyakumari", "Kanyakumari", "கன்னியாகுமரி"},
	}
	var distChips []string
	for _, d := range topDistricts {
		distChips = append(distChips, fmt.Sprintf(`<a href="/district/%s" style="color:#cbd5e1;background:#111e30;border:1px solid #1e2d42;padding:4px 10px;border-radius:14px;text-decoration:none;">%s (%s)</a>`, d.slug, d.name, d.ta))
	}

	return fmt.Sprintf(`
    <div style="margin-bottom:18px;padding:14px 16px;background:#0d1829;border-left:3px solid #ef4444;border-radius:6px;font-size:0.88rem;line-height:1.65;color:#cbd5e1;">
      <p style="margin:0 0 6px;color:#f1f5f9;">%s</p>
      <p style="margin:0;color:#94a3b8;">%s</p>
    </div>
    <div style="margin-bottom:14px;padding:12px 16px;background:#0d1421;border:1px solid #1a2540;border-radius:6px;display:flex;flex-wrap:wrap;gap:12px;font-size:0.82rem;">
      <span style="font-weight:700;color:#ef4444;">🏛️ பிற செய்திப் பிரிவுகள்:</span>
      %s
    </div>
    <div style="margin-bottom:20px;display:flex;flex-wrap:wrap;gap:8px;align-items:center;font-size:0.78rem;">
      <span style="font-weight:700;color:#94a3b8;">📍 முக்கிய மாவட்டச் செய்திகள்:</span>
      %s
    </div>`,
		html.EscapeString(prof.OverviewTA),
		html.EscapeString(prof.OverviewEN),
		strings.Join(catLinks, "\n      "),
		strings.Join(distChips, "\n      "),
	)
}

// renderArticleHubInternalLinks builds contextual internal links from an individual news article
// back to its District Hub, neighboring regional districts, Category Hub, and reader FAQ context.
func renderArticleHubInternalLinks(district, category, districtURL, categoryURL string) string {
	taDist := districtTamilMap[district]
	if taDist == "" {
		taDist = "தமிழ்நாடு"
	}
	zone := getDistrictZone(district)

	var peerLinks []string
	for _, peer := range zone.Peers {
		if strings.EqualFold(peer, district) {
			continue
		}
		pSlug := districtToSlug(peer)
		if pSlug != "" {
			peerLinks = append(peerLinks, fmt.Sprintf(`<a href="/district/%s" style="color:#38bdf8;text-decoration:none;">%s News</a>`, pSlug, html.EscapeString(peer)))
		}
		if len(peerLinks) >= 5 {
			break
		}
	}

	peerRow := ""
	if len(peerLinks) > 0 {
		peerRow = fmt.Sprintf(`<div style="margin-top:8px;font-size:0.8rem;color:#94a3b8;display:flex;flex-wrap:wrap;gap:10px;align-items:center;"><span>🗺️ அருகிலுள்ள மாவட்டச் செய்திகள்:</span> %s</div>`, strings.Join(peerLinks, " &bull; "))
	}

	return fmt.Sprintf(`
    <nav aria-label="Related Topic and District Hubs" style="margin-top:18px;padding:14px 16px;background:#091322;border:1px solid #1e293b;border-radius:8px;">
      <div style="font-size:0.85rem;font-weight:700;color:#f8fafc;margin-bottom:8px;">🔎 மேலும் தொடர்புடைய செய்தித் தொகுப்புகள் | Explore Related Coverage</div>
      <div style="display:flex;flex-wrap:wrap;gap:10px;font-size:0.82rem;">
        <a href="%s" style="background:#111e30;border:1px solid #1e3a5f;color:#38bdf8;padding:6px 12px;border-radius:6px;text-decoration:none;font-weight:600;">📍 %s News Today (%s செய்திகள்) →</a>
        <a href="%s" style="background:#111e30;border:1px solid #1e3a5f;color:#38bdf8;padding:6px 12px;border-radius:6px;text-decoration:none;font-weight:600;">🏷️ Tamil Nadu %s News →</a>
        <a href="/category/civic" style="background:#111e30;border:1px solid #1e293b;color:#cbd5e1;padding:6px 12px;border-radius:6px;text-decoration:none;">📋 TNPSC &amp; அரசு அறிவிப்புகள்</a>
        <a href="/category/business" style="background:#111e30;border:1px solid #1e293b;color:#cbd5e1;padding:6px 12px;border-radius:6px;text-decoration:none;">🥇 இன்றைய தங்கம் விலை</a>
        <a href="/user-corner" style="background:#111e30;border:1px solid #1e293b;color:#f59e0b;padding:6px 12px;border-radius:6px;text-decoration:none;">✍️ வாசகர் அரங்கம்</a>
      </div>
      %s
      <details style="margin-top:12px;padding-top:10px;border-top:1px solid #1e293b;font-size:0.8rem;color:#94a3b8;">
        <summary style="cursor:pointer;color:#cbd5e1;font-weight:600;">ℹ️ TN24 செய்தி சரிபார்ப்பு &amp; ஆதாரக் கொள்கை (Editorial Verification FAQ)</summary>
        <p style="margin:6px 0 0;line-height:1.6;">இச்செய்தி TN24 ஆசிரியர் குழுவால் அதிகாரப்பூர்வ ஆதாரங்களின் அடிப்படையில் சரிபார்க்கப்பட்டு வெளியிடப்பட்டுள்ளது. %s மாவட்டத்தின் உடனுக்குடன் செய்திகளை <a href="%s" style="color:#38bdf8;">%s மாவட்டப் பக்கத்திலும்</a>, எங்கள் <a href="/editorial" style="color:#38bdf8;">ஆசிரியக் கொள்கையிலும் (Editorial Policy)</a> காணலாம்.</p>
      </details>
    </nav>`,
		districtURL, html.EscapeString(district), html.EscapeString(taDist),
		categoryURL, html.EscapeString(category),
		peerRow,
		html.EscapeString(taDist), districtURL, html.EscapeString(taDist),
	)
}

// renderAll38DistrictsAndCategoriesDirectory outputs a compact, crawlable 1-click HTML directory
// of all 38 Tamil Nadu districts and 8 core categories for the Homepage SSR section.
func renderAll38DistrictsAndCategoriesDirectory() string {
	orderedDistricts := []string{
		"Chennai", "Coimbatore", "Madurai", "Tiruchirappalli", "Salem", "Tirunelveli",
		"Tiruppur", "Erode", "Vellore", "Thanjavur", "Dindigul", "Kanyakumari",
		"Thoothukudi", "Chengalpattu", "Kanchipuram", "Tiruvallur", "Cuddalore", "Villupuram",
		"Tiruvannamalai", "Krishnagiri", "Dharmapuri", "Namakkal", "Karur", "Nilgiris",
		"Pudukkottai", "Sivagangai", "Virudhunagar", "Ramanathapuram", "Theni", "Tenkasi",
		"Nagapattinam", "Tiruvarur", "Mayiladuthurai", "Ariyalur", "Perambalur", "Kallakurichi",
		"Ranipet", "Tirupathur",
	}

	var distLinks strings.Builder
	for _, d := range orderedDistricts {
		slug := districtToSlug(d)
		ta := districtTamilMap[d]
		label := d
		if ta != "" {
			label = fmt.Sprintf("%s (%s)", ta, d)
		}
		distLinks.WriteString(fmt.Sprintf(
			`<a href="/district/%s" style="color:#1e293b;background:#ffffff;border:1px solid #cbd5e1;padding:4px 9px;border-radius:6px;font-size:0.78rem;text-decoration:none;font-weight:600;">%s</a>`,
			slug, html.EscapeString(label),
		))
	}

	cats := []struct{ slug, label string }{
		{"news", "📰 முக்கிய செய்திகள் (Tamil Nadu News)"},
		{"politics", "🏛️ அரசியல் (Politics)"},
		{"civic", "📋 அரசு வேலை & TNPSC (Civic & Jobs)"},
		{"business", "🥇 தங்கம் விலை & வணிகம் (Business)"},
		{"sports", "🏏 விளையாட்டு (Sports)"},
		{"entertainment", "🎬 தமிழ் சினிமா (Cinema)"},
		{"technical", "💻 தொழில்நுட்பம் & AI (Tech)"},
		{"crime", "⚖️ குற்றம் & சட்டம் (Crime & Law)"},
	}
	var catLinks strings.Builder
	for _, c := range cats {
		catLinks.WriteString(fmt.Sprintf(
			`<a href="/category/%s" style="color:#1557bf;background:#eff6ff;border:1px solid #bfdbfe;padding:5px 11px;border-radius:6px;font-size:0.8rem;text-decoration:none;font-weight:700;">%s</a>`,
			c.slug, html.EscapeString(c.label),
		))
	}

	return fmt.Sprintf(`
    <nav aria-label="Tamil Nadu 38 Districts and News Categories Directory" style="margin-top:24px;padding:18px;background:#f1f5f9;border:1px solid #e2e8f0;border-radius:10px;">
      <h2 style="font-size:1.08rem;font-weight:800;color:#0f172a;margin:0 0 10px;">🗺️ தமிழ்நாடு 38 மாவட்ட செய்திகள் &amp; பிரிவுகள் | Browse All 38 Districts &amp; Categories</h2>
      <div style="display:flex;flex-wrap:wrap;gap:8px;margin-bottom:14px;">%s</div>
      <div style="display:flex;flex-wrap:wrap;gap:6px;">%s</div>
    </nav>`, catLinks.String(), distLinks.String())
}

// buildStaticPageStructuredData generates WebPage / AboutPage / ContactPage + BreadcrumbList JSON-LD for static pages.
func buildStaticPageStructuredData(title, metaDesc, canonicalURL string) string {
	pageType := "WebPage"
	shortName := "Page"
	switch {
	case strings.HasSuffix(canonicalURL, "/about"):
		pageType = "AboutPage"
		shortName = "About TN24"
	case strings.HasSuffix(canonicalURL, "/contact"):
		pageType = "ContactPage"
		shortName = "Contact TN24"
	case strings.HasSuffix(canonicalURL, "/editorial"):
		shortName = "Editorial Policy"
	case strings.HasSuffix(canonicalURL, "/privacy"):
		shortName = "Privacy Policy"
	case strings.HasSuffix(canonicalURL, "/terms"):
		shortName = "Terms of Service"
	}

	graph := map[string]interface{}{
		"@context": "https://schema.org",
		"@graph": []map[string]interface{}{
			{
				"@type":       pageType,
				"@id":         canonicalURL + "#webpage",
				"url":         canonicalURL,
				"name":        title,
				"description": metaDesc,
				"inLanguage":  []string{"ta", "en-IN"},
				"isPartOf": map[string]string{
					"@id": "https://www.tn24.in/#website",
				},
			},
			{
				"@type": "BreadcrumbList",
				"itemListElement": []map[string]interface{}{
					{
						"@type":    "ListItem",
						"position": 1,
						"name":     "TN24 Home",
						"item":     "https://www.tn24.in/",
					},
					{
						"@type":    "ListItem",
						"position": 2,
						"name":     shortName,
						"item":     canonicalURL,
					},
				},
			},
		},
	}
	b, _ := json.Marshal(graph)
	return string(b)
}

// resolveBrandProfileImagePath locates tn24_social_profile_logo.jpg across container/workspace relative paths.
func resolveBrandProfileImagePath() string {
	candidates := []string{
		"tn24_social_profile_logo.jpg",
		filepath.Join("..", "tn24_social_profile_logo.jpg"),
		filepath.Join("..", "..", "tn24_social_profile_logo.jpg"),
		"/app/tn24_social_profile_logo.jpg",
		"/Users/rahamathalikhan/Documents/tn-now/tn24_social_profile_logo.jpg",
	}
	if exe, err := os.Executable(); err == nil {
		exeDir := filepath.Dir(exe)
		candidates = append(candidates,
			filepath.Join(exeDir, "tn24_social_profile_logo.jpg"),
			filepath.Join(exeDir, "..", "tn24_social_profile_logo.jpg"),
		)
	}
	for _, p := range candidates {
		if info, err := os.Stat(p); err == nil && !info.IsDir() {
			return p
		}
	}
	return ""
}
