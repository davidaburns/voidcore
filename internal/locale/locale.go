package locale

var locales = map[string]uint8{
	"enUS": 0,
	"enGB": 0,
	"koKR": 1,
	"frFR": 2,
	"deDE": 3,
	"zhCN": 4,
	"zhTW": 5,
	"esES": 6,
	"esMX": 7,
	"ruRU": 8,
}

func ValueFromName(name string) uint8 {
	return locales[name]
}
