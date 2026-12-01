package main

import "logger/pocketlog"

func main() {
	lgr := pocketlog.New(pocketlog.LevelInfo, nil)
	lgr.Debugf("This is a debug message: %s", "not shown")
	lgr.Infof("This is an info message: %s", "shown")
	lgr.Errorf("This is an error message: %s", "shown")
}
