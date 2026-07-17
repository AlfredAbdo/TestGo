package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"text/template"
)

var print = fmt.Println
var printf = fmt.Printf

func sum(nums ...int) int {
	total := 0
	for _, num := range nums {
		total += num
	}
	return total
}

func main() {
	/* print("Example 1:")
	example1() */

	/* print("Example 2:")
	example2() */

	/* print("Example 3:")
	example3() */

	/* print("Example 4:")
	example4() */

	print("Example 5:")
	example5()
}

func example1() {
	print("Sum: ", sum(1, 4))
}

func example2() {
	for _, c := range "go" {
		printf("Rune: %c\n", c)
	}
}

func example3() {
	Create := func(name, txt string) *template.Template {
		return template.Must(template.New(name).Parse(txt))
	}
	Execute := func(tmpl *template.Template, data any) {
		tmpl.Execute(os.Stdout, data)
	}

	t1 := Create("t1", "Value is {{.}}\n")
	Execute(t1, "some text")
	Execute(t1, 5)
	Execute(t1, []string{
		"Go",
		"Rust",
		"C++",
		"C#",
		"Java",
		"Kotlin",
	})

	t2 := Create("t2", "Name: {{.Name}}\n")
	Execute(t2, struct{ Name string }{"John Doe"})
	Execute(t2, map[string]string{"Name": "Jane Doe"})

	t3 := Create("t3", "{{if . -}} Yes {{else -}} No {{end}}\n")
	Execute(t3, "not empty")
	Execute(t3, "")

	t4 := Create("t4", "Range: {{range .}}{{.}} {{end}}\n")
	Execute(t4, []string{
		"Go",
		"Rust",
		"C++",
		"C#",
		"Java",
		"Kotlin",
	})
}

func example4() {
	type response1 struct {
		Page   int
		Fruits []string
	}

	type response2 struct {
		Page          int      `json:"page"`
		Fruits        []string `json:"fruits"`
		notSerialized int
	}

	MustUnmarshal := func(data []byte, v any) {
		if errorJson := json.Unmarshal(data, v); errorJson != nil {
			panic(errorJson)
		}
	}

	jsonBool, _ := json.Marshal(true)
	print(string(jsonBool))

	jsonString, _ := json.Marshal("test")
	print(string(jsonString))

	jsonArray, _ := json.Marshal([]string{"Go", "Rust", "C++", "C#"})
	print(string(jsonArray))

	jsonMap, _ := json.Marshal(map[string]int{"apple": 5, "lettuce": 7})
	print(string(jsonMap))

	json1Response1, _ := json.Marshal(response1{Page: 2, Fruits: []string{"apple", "orange"}})
	print(string(json1Response1))

	json1Response2, _ := json.Marshal(response2{Page: 2, Fruits: []string{"apple", "orange"}})
	print(string(json1Response2))

	var dat map[string]any

	json2Bytes := []byte(`{"num":6.13,"strs":["a","b"]}`)
	MustUnmarshal(json2Bytes, &dat)
	num := dat["num"].(float64)
	strs := dat["strs"].([]any)
	print(dat, " num:", num, " strs[0]: ", strs[0].(string))

	input3 := `{"page": 1, "fruits": ["apple", "peach"]}`
	output3 := response2{}
	MustUnmarshal([]byte(input3), &output3)
	printf("%#v\n", output3)

	jsonEncoder4 := json.NewEncoder(os.Stdout)
	_ = jsonEncoder4.Encode(map[string]int{"apple": 5, "banana": 7})

	jsonDecoder5 := json.NewDecoder(strings.NewReader(`{"page": 1, "fruits": ["apple", "banana", "peach"]}`))
	output5 := response2{}
	_ = jsonDecoder5.Decode(&output5)
	output5.notSerialized = 1
	printf("%#v\n", output5)
}

func example5() {
	print("gobyexample.com:")
	response, err := http.Get("https://gobyexample.com")
	if err != nil {
		panic(err)
	}
	defer response.Body.Close()

	print("Response Status: ", response.Status)

	scanner := bufio.NewScanner(response.Body)
	const scannerMax = 5
	for scannerIndex := 0; scanner.Scan() && scannerIndex < scannerMax; scannerIndex++ {
		fmt.Println(scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}
}
