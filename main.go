package main

import (
	"fmt"
	"log"
	"os"
)

func main() {
	if os.Geteuid() != 0 {
		log.Println("warning: run with sudo if accelerometer reads fail")
	}

	options := []MenuOption{
		{
			Label:       "Mouse Tilt",
			Description: "Tilt your laptop to move the mouse pointer.",
			Run:         RunMouseMode,
		},
		{
			Label:       "Window Gravity",
			Description: "Tilt your laptop to push visible macOS windows.",
			Run:         RunWindowMode,
		},
		{
			Label:       "Window Gravity Focused",
			Description: "Tilt your laptop to move only the active window.",
			Run:         RunFocusedWindowMode,
		},
		{
			Label:       "All (Both mouse and window gravity)",
			Description: "Tilt to move mouse and visible windows together.",
			Run:         RunAllMode,
		},
		{
			Label:       "Sensor Monitor",
			Description: "Show live accelerometer values.",
			Run:         RunSensorMode,
		},
		{
			Label:       "Exit",
			Description: "Quit.",
			Run: func() error {
				fmt.Println("Bye.")
				return nil
			},
		},
	}

	choice, err := SelectMenuOption(options)
	if err != nil {
		log.Fatal(err)
	}
	if choice < 0 || choice >= len(options) {
		log.Fatal("invalid option")
	}

	if err := options[choice].Run(); err != nil {
		log.Fatal(err)
	}
}
