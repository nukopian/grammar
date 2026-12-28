// A query language for searching jobs, parsed two ways, with Participle and
// with grammar: the same queries, the same trees, and some broken queries.
package main

import (
	"encoding/json"
	"fmt"
)

const query = `FIND jobs
WHERE (remote = true OR location = "Southampton") AND salary >= 45000
SORT BY salary DESC
LIMIT 20`

var broken = []string{
	"FIND",
	"FIND jobs WHERE salary >=",
	"FIND jobs WHERE (remote = true",
	"FIND jobs WHERE salary => 45000",
	"FIND jobs LIMIT many",
	"FIND jobs LIMIT 20 SORT BY salary",
}

func main() {
	p, errP := withParticiple(query)
	g, errG := withGrammar(query)
	fmt.Println(asJSON(p), errP)
	fmt.Println("the same tree from grammar:", asJSON(p) == asJSON(g), errG)
	for _, text := range broken {
		_, errP := withParticiple(text)
		_, errG := withGrammar(text)
		fmt.Printf("%s\n  Participle: %v\n  grammar:    %v\n", text, errP, errG)
	}
}

func asJSON(tree any) string {
	out, err := json.Marshal(tree)
	if err != nil {
		return err.Error()
	}
	return string(out)
}
