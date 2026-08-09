# Task Execution Engine

## Overview

The **Task Execution Engine** is designed to execute a collection of interdependent tasks efficiently while respecting dependency constraints. The system ensures maximum parallelism while maintaining correctness based on task dependencies.

---

## Problem Statement

Design and implement a system that executes a list of tasks as fast as possible with the following rules:

* Each task may depend on one or more other tasks.
* The dependency graph is always a **Directed Acyclic Graph (DAG)** (no cycles).
* A task can only run after all its dependencies have completed successfully.
* Tasks with no dependencies (or whose dependencies are completed) can run concurrently.
* If any task fails:

    * All tasks depending on it (directly or transitively) must be **skipped**.

---

## Key Concepts

### 1. Task

A unit of work with:

* Unique identifier
* Execution logic
* List of dependencies

### 2. Dependency Graph

* Represented as a DAG
* Nodes = Tasks
* Edges = Dependency relationships

### 3. Execution Rules

* Execute tasks in **topological order**
* Enable **parallel execution** where possible
* Handle **failure propagation**

---

## System Design

### Components

1. **Task Definition**

   ```go
   type Task struct {
       ID           string
       Dependencies []string
       Execute      func(inputs map[string]interface{}) (interface{}, error)
   }
   ```

2. **Task State**

   ```go
   type TaskState struct {
       Task                  *Task
       RemainingDependencies int
       Dependents            []string
       Status                string // Pending, Running, Success, Failed, Skipped
   }
   ```

3. **Scheduler / Engine**

    * Maintains:

        * Task states
        * Dependency counts
        * Execution queue
    * Responsible for:

        * Scheduling ready tasks
        * Managing concurrency
        * Handling failures

---

## Execution Flow

1. Initialize all tasks:

    * Compute `RemainingDependencies`
    * Build reverse dependency graph

2. Add tasks with `0 dependencies` to the execution queue

3. Worker pool executes tasks concurrently:

    * On success:

        * Reduce dependency count of dependents
        * Add newly ready tasks to queue
    * On failure:

        * Mark task as failed
        * Recursively mark all dependents as **skipped**

4. Continue until:

    * All tasks are either:

        * Success
        * Failed
        * Skipped

---

## Concurrency Model

* Use **worker pool** with goroutines
* Use **channel/queue** for ready tasks
* Use synchronization primitives like:

    * `sync.WaitGroup`
    * `mutex` (if needed for shared state)

---

## Failure Handling

* If a task fails:

    * Do not execute its dependents
    * Propagate skip status downstream

Example:

```
A → B → C
     ↓
     D
```

If **B fails**:

* C → Skipped
* D → Skipped

---

## Example

### Input Tasks

| Task | Dependencies |
| ---- | ------------ |
| A    | -            |
| B    | A            |
| C    | A            |
| D    | B, C         |

### Execution

1. Run A
2. Run B and C (parallel)
3. Run D (after B & C complete)

---

## Optimizations

* Batch scheduling of ready tasks
* Avoid lock contention with atomic counters
* Use bounded worker pool for controlled concurrency
* Cache task results if needed

---

## Edge Cases

* Empty task list
* Single task
* Deep dependency chains
* Wide DAG (high parallelism)
* Failure at root node

---

## Future Enhancements

* Retry mechanism for failed tasks
* Timeout support per task
* Priority-based scheduling
* Distributed execution
* Observability (metrics, logs, tracing)

---

## Summary

This system ensures:

* Correct execution order using DAG
* Maximum concurrency
* Robust failure handling with skip propagation

It is widely applicable in:

* Workflow engines
* Build systems
* Data pipelines
* Job schedulers
