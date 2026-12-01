package main

import "gordle/gordle"

func main() {
	g := gordle.New()
	g.GameStart()
	g.GameLoop()
}
