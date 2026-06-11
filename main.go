package main

import (
	"database/sql"
	"fmt"
	"io"
	"log"
	_ "modernc.org/sqlite"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

func main() {
	fmt.Println("Hello, world!")

	const db_name = "db.sqlite"
	db, err := sql.Open("sqlite", db_name)
	if err != nil {
		log.Fatal(err)
	}
	if err = db.Ping(); err != nil {
		log.Fatal(err)
	}

	// create the table
	createCmd, err := os.ReadFile("create.sql")
	if err != nil {
		log.Fatal(err)
	}
	_, err = db.Exec(string(createCmd))
	if err != nil {
		log.Fatal(err)
	}

	// set up server (TODO) or read question to run from cli
	// add args for e.g. printing db results, add "flag" subcommands
	if len(os.Args) < 2 {
		log.Fatal("no arguments specified")
	}
	switch os.Args[1] {
	case "server":
		log.Fatal("server not yet implemented")
	default:
		qf, err := lookupQuestion(os.Args[1])
		if err != nil {
			log.Fatal(err)
		}

		// run solution for user-selected day
		start := time.Now()
		rd, err := qf()
		if err != nil {
			log.Fatal(err)
		}
		rd.Runtime = time.Now().Sub(start)
		fmt.Printf("function runtime: %v\n", rd.Runtime)

		// user checks results and updates RunData.Correct
		fmt.Printf("answer: %v, is this correct? ", rd.Answer)
		userValidateAnswer(&rd)

		// log results to db
		runId, err := AddRun(db, rd)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("ID of added run: %v\n", runId)
	}
}

func userValidateAnswer(rd *RunData) {
	// TODO: can we do this via http requests instead?
	// e.g. fill the form, POST it, and get the response? with no user intervention
	const errString = "Input not valid, please respond with 'y', 'yes', 'n', or 'no'"
	var isCorrect string
	for {
		_, err := fmt.Scanln(&isCorrect)
		if err != nil {
			fmt.Println(errString)
			continue
		}
		isCorrect = strings.ToLower(isCorrect)
		if isCorrect == "yes" || isCorrect == "y" {
			rd.Correct = true
		} else if isCorrect == "no" || isCorrect == "n" {
			rd.Correct = false
		} else {
			fmt.Println(errString)
			continue
		}
		return
	}
}

// TODO: add string input for function input data (not always used)?
// No: this should be responsibility of the func? (wrapped in reusable curl type func)
type questionFunc func() (RunData, error)

var questionFuncMap = map[int][]questionFunc{
	1: []questionFunc{Day1Part1},
}

func lookupQuestion(s string) (questionFunc, error) {
	// expect form "x-y" for day x part y
	// split string of that form, return questionFuncMap[x][y] if y < len(questionFuncMap[x]) and x in questionFuncMap
	// TODO: shift down so day 1 part 1 is [0]th in list
	x, y := 1, 0
	qfs, ok := questionFuncMap[x]
	if !ok {
		return nil, fmt.Errorf("lookupQuestion: day %v not found", x)
	}
	if y >= len(qfs) {
		return nil, fmt.Errorf("lookupQuestion: for day %v, part %v not found", x, y)
	}
	fmt.Printf("Running day %v part %v\n", x, y)
	return qfs[y], nil
}

type RunData struct {
	QuestionDay  int
	QuestionPart int
	Answer       string
	Correct      bool
	Runtime      time.Duration
}

func AddRun(db *sql.DB, rd RunData) (int64, error) {
	result, err := db.Exec("INSERT INTO aoc25 (question_day, question_part, answer, correct, runtime_us) VALUES (?, ?, ?, ?, ?)",
		rd.QuestionDay, rd.QuestionPart, rd.Answer, rd.Correct, rd.Runtime.Microseconds())
	if err != nil {
		return 0, fmt.Errorf("AddRun: %v", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("AddRun: %v", err)
	}
	return id, nil
}

func InputUrlToFilename(s string) string {
	// make dir to hold all cached files?
	return strings.Replace(s, "/", "_", -1)
}

func getNetworkInput(urlpath string) ([]byte, error) {
	u, err := url.Parse("https://adventofcode.com" + urlpath)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequest("GET", u.String(), nil)
	if err != nil {
		return nil, err
	}
	cookies, err := http.ParseCookie("session=53616c7465645f5fe15cc3ffdf7764718b3e778992293ab8ee321d104febbe18f0b5e6957ace437207f14cf8c4c9cedca1b4b803ce6d83201f179db2c4f5b080")
	if err != nil {
		return nil, err
	}
	req.AddCookie(cookies[0])
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}
	return body, nil
}

func GetInput(urlpath string) ([]byte, error) {
	cacheFile := InputUrlToFilename(urlpath)
	b, err := os.ReadFile(cacheFile)
	if err != nil {
		b, err = getNetworkInput(urlpath)
		if err != nil {
			return nil, fmt.Errorf("GetInput: %v", err)
		}
		os.WriteFile(cacheFile, b, 0666)
	}
	return b, nil
}
