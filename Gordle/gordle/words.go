package gordle

import "math/rand/v2"

var words = []string{
	"Black",
	"White",
	"Green",
	"Yellow",
	"Brown",
	"Purple",
	"Orange",
	"Pink",
	"Gray",
	"Blue",
	"Red",
	"Violet",
	"Indigo",
	"Cyan",
}

func getWord() string {
	word := rand.IntN(len(words))
	return words[word]
}
