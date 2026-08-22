package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

const defaultStorePath = "evalq.json"

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "evalq:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	storePath := os.Getenv("EVALQ_STORE")
	if storePath == "" {
		storePath = defaultStorePath
	}
	if len(args) > 0 && strings.HasPrefix(args[0], "--store=") {
		storePath = strings.TrimPrefix(args[0], "--store=")
		args = args[1:]
	} else if len(args) >= 2 && args[0] == "--store" {
		storePath = args[1]
		args = args[2:]
	}
	if len(args) == 0 {
		return errors.New("usage: evalq [--store path] <add|list|next|done|report>")
	}
	switch args[0] {
	case "add":
		return addCmd(storePath, args[1:])
	case "list":
		return listCmd(storePath)
	case "next":
		return nextCmd(storePath)
	case "done":
		return doneCmd(storePath, args[1:])
	case "report":
		return reportCmd(storePath)
	default:
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func addCmd(storePath string, args []string) error {
	prio := 0
	var file string
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "--prio":
			if i+1 >= len(args) {
				return errors.New("--prio requires a value")
			}
			n, err := strconv.Atoi(args[i+1])
			if err != nil {
				return fmt.Errorf("invalid priority %q", args[i+1])
			}
			prio = n
			i++
		case strings.HasPrefix(args[i], "-"):
			return fmt.Errorf("unknown flag %q", args[i])
		default:
			if file != "" {
				return errors.New("only one cases file may be added at a time")
			}
			file = args[i]
		}
	}
	if file == "" {
		return errors.New("add requires a cases file")
	}
	cases, err := parseCasesFile(file)
	if err != nil {
		return err
	}
	s, err := loadStore(storePath)
	if err != nil {
		return err
	}
	for _, c := range cases {
		s.Add(c.Name, c.Command, prio)
	}
	if err := saveStore(storePath, s); err != nil {
		return err
	}
	fmt.Printf("queued %d jobs at priority %d\n", len(cases), prio)
	return nil
}

func listCmd(storePath string) error {
	s, err := loadStore(storePath)
	if err != nil {
		return err
	}
	if len(s.Jobs) == 0 {
		fmt.Println("queue is empty")
		return nil
	}
	for _, j := range s.Jobs {
		fmt.Printf("%s\t%s\tpriority=%d\t%s\n", j.ID, j.Status, j.Priority, j.Name)
	}
	return nil
}

func nextCmd(storePath string) error {
	s, err := loadStore(storePath)
	if err != nil {
		return err
	}
	job, ok := s.Next()
	if !ok {
		fmt.Println("no queued jobs")
		return nil
	}
	if err := saveStore(storePath, s); err != nil {
		return err
	}
	fmt.Printf("%s\t%s\t%s\n", job.ID, job.Name, job.Command)
	return nil
}

func doneCmd(storePath string, args []string) error {
	if len(args) != 1 {
		return errors.New("done requires a job id")
	}
	s, err := loadStore(storePath)
	if err != nil {
		return err
	}
	job, ok := s.Done(args[0])
	if !ok {
		return fmt.Errorf("job %q not found", args[0])
	}
	if err := saveStore(storePath, s); err != nil {
		return err
	}
	fmt.Printf("completed %s\t%s\n", job.ID, job.Name)
	return nil
}

func reportCmd(storePath string) error {
	s, err := loadStore(storePath)
	if err != nil {
		return err
	}
	st := s.Stats(time.Now().UTC())
	fmt.Printf("queued=%d running=%d done=%d completed_24h=%d\n", st.Queued, st.Running, st.Done, st.CompletedLast24h)
	return nil
}
