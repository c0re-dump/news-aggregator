package config

// Category is one of the fixed news categories. The order of Categories is
// the order of the tabs in the page and of the list sent to Claude.
type Category struct {
	Key   string // stored in videos.category
	Label string // Bulgarian label shown in the page
	Guide string // short guidance for Claude
}

var Categories = []Category{
	{"domestic_politics", "Вътрешна политика", "Bulgarian parliament, government, parties, ministers, political scandals."},
	{"elections", "Избори", "Elections, campaigns, polls, voting, referendums (Bulgarian or foreign)."},
	{"local", "Местни новини", "City/municipality/regional news: mayors, local infrastructure, local incidents."},
	{"world", "Световни новини", "Foreign affairs, international politics, wars, EU/NATO, other countries."},
	{"economy", "Икономика и бизнес", "Economy, prices, inflation, euro adoption, budget, taxes, markets, companies, energy prices."},
	{"justice_crime", "Съд и криминални", "Courts, prosecution, police, arrests, crime, corruption investigations."},
	{"society", "Общество", "Healthcare, education, social issues, protests, strikes, pensions, consumer topics."},
	{"incidents", "Инциденти и бедствия", "Accidents, fires, floods, weather emergencies, disasters."},
	{"tech_science", "Технологии и наука", "Technology, AI, science, space, innovation."},
	{"culture_lifestyle", "Култура и лайфстайл", "Culture, celebrities, entertainment, food, travel, behind-the-scenes."},
	{"sport", "Спорт", "Sports."},
	{"other", "Друго", "Anything that fits none of the above."},
}

// Format is how a video is made: interview, report, panel or full show.
type Format struct {
	Key   string // stored in videos.format
	Label string // Bulgarian label shown in the page
}

var Formats = []Format{
	{"interview", "Интервю / гост в студио"},
	{"report", "Репортаж / новина"},
	{"panel", "Дискусия / коментар"},
	{"full_show", "Цяло предаване / емисия"},
}

// ShowAliases maps other spellings of a TV show to the one to use.
// Keys are compared ignoring case (see classify.NormShow).
var ShowAliases = map[string]string{
	"Euronews Primetime": "Euronews PrimeTime",
	"PrimeTime":          "Euronews PrimeTime",
	"Извън ефир с Мария Цънцарова": "Извън ефир",
	"Новините обяснени":            "Новините на Дарик обяснени",
	"BTV Новините":                 "bTV Новините",
	"BTV Времето":                  "bTV Времето",
	"BTV Светът":                   "bTV Светът",
}
