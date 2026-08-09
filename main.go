package main

import "fmt"

func main() {

	t := []*Task{
		{
			id:           "a",
			dependencies: []string{"b"},
			execution: func(map[string]string) (string, error) {
				return "task a completed", nil
			},
		},
		{
			id:           "b",
			dependencies: []string{"c"},
			execution: func(map[string]string) (string, error) {
				return "task b completed", nil
			},
		},
		{
			id:           "c",
			dependencies: []string{"d"},
			execution: func(map[string]string) (string, error) {
				return "", fmt.Errorf("something went wrong")
			},
		},
		{
			id:           "d",
			dependencies: []string{},
			execution: func(map[string]string) (string, error) {
				return "task d completed", nil
			},
		},
	}

	s := Schedular{}
	s.Start(t)
	s.BuildReverseGraph(t)
	s.Run()

}
