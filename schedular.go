package main

import (
	"fmt"
	"sync"
)

type TaskState struct {
	task                  *Task
	remainingDependencies int
	dependent             []string
}

type Schedular struct {
	process map[string]*TaskState
	mu      sync.Mutex
	wg      sync.WaitGroup
	ch      chan string
}

func (s *Schedular) Start(tasks []*Task) {
	s.process = make(map[string]*TaskState, len(tasks))
	for _, t := range tasks {
		s.process[t.id] = &TaskState{
			task:                  t,
			remainingDependencies: len(t.dependencies),
		}
	}
}

// Reverse the graph
func (s *Schedular) BuildReverseGraph(tasks []*Task) {
	for _, t := range tasks {
		for _, dep := range t.dependencies {
			s.process[dep].dependent = append(s.process[dep].dependent, t.id)
		}
	}
}

func (s *Schedular) Run() {
	s.ch = make(chan string, len(s.process))

	go func() {
		for t := range s.ch {
			s.Execution(t)
		}
	}()

	for _, t := range s.process {
		if t.remainingDependencies == 0 {
			s.wg.Add(1)
			s.ch <- t.task.id
		}
	}
	s.wg.Wait()
}

func (s *Schedular) Execution(id string) {
	run := s.process[id].task.execution
	fmt.Printf("execution is complete for task %s\n", id)
	if run != nil {
		for _, dep := range s.process[id].dependent {
			s.process[dep].remainingDependencies--
			if s.process[dep].remainingDependencies == 0 {
				s.wg.Add(1)
				s.ch <- dep
			}
		}
	} else {
		for _, dep := range s.process[id].dependent {
			s.process[dep].task.execution = func(map[string]string) (string, error) {
				return "", fmt.Errorf("dependency got failed, cann't  execute this task")
			}
		}
	}
	s.wg.Done()
}
