package gordle

import (
	"fmt"
	"io"
	"os"
	"strings"
)

type Solution struct {
	word string
}

func New() *Solution {
	return &Solution{word: getWord()}
}

// Just prints the three first lines
func (s *Solution) GameStart() {
	fmt.Printf("Welcome to Gordle!\n")
	fmt.Printf("Guess the word in 6 tries.\n")
	Solution := Solution{word: s.word}
	fmt.Printf("The word has %d letters.\n", len(Solution.word))
}

// Starts the game loop
func (s *Solution) GameLoop() {
	var guess string
	for i := 0; i < 6; i++ {
		fmt.Printf("Enter your guess: ")
		fmt.Scanln(&guess)
		if len(guess) != len(s.word) {
			fmt.Printf("Guess must be %d letters long.\n", len(s.word))
			i--
			continue
		}
		if guess == s.word {
			fmt.Printf("Congratulations! You guessed the word!\n")
			return
		} else {
			s.feedback(os.Stdout, guess)
		}
	}
}

func (s *Solution) feedback(output io.Writer, guess string) {
	switch {
	case guess == s.word:
		fmt.Fprintf(output, "Good Job the word was %v", s.word)
	case guess != s.word:
		for i := 0; i < len(guess); i++ {
			switch {
			case guess[i] == s.word[i]:
				fmt.Fprintf(output, "%c is in the correct position\n", guess[i])
			case strings.Contains(s.word, string(guess[i])):
				fmt.Fprintf(output, "%c is in the word but in the wrong position\n", guess[i])
			default:
				fmt.Fprintf(output, "%c is not in the word\n", guess[i])
			}
		}
	}
}
