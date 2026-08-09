package main

type Task struct {
	id           string
	dependencies []string
	execution    func(map[string]string) (string, error)
}
