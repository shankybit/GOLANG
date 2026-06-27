package main

import (
	"fmt"
	"strconv"
	"strings"
)

func main() {

	str := "Hello go !!"
	fmt.Println(len(str))

	str1 := "Hello"
	str2 := "World"

	result := str1 + " " + str2

	fmt.Println(result)
	fmt.Println(str[0])
	fmt.Println(str[1:7])

	num := 18
	str3 := strconv.Itoa(num)

	fmt.Println(len(str3))

	// fruits := "apple,banana,orange"
	// fruits1 := "apple-banana-orange-apple-apple"

	// parts := strings.Split(fruits, ",")
	// parts1 := strings.Split(fruits1, "-")

	// fmt.Println(parts)
	// fmt.Println(parts1)

	// countries := []string{"Germany", "France", "Italy"}
	// joined := strings.Join(countries, " ")
	// fmt.Println(joined)

	// fmt.Println(strings.Contains(joined, "Ger"))
	// newfrt := strings.Replace(fruits1, "app", "lemon", 2)

	// fmt.Println(newfrt)

	// strwspace := "   Hello Everyone !! "
	// fmt.Println(strwspace)

	// fmt.Println(strings.TrimSpace(strwspace))

	// strwspace = strings.ToUpper(strwspace)
	// fmt.Println(strwspace)

	// strwspace = strings.ToLower(strwspace)
	// fmt.Println(strwspace)

	// fmt.Println(strings.Repeat("foo ", 3))
	// fmt.Println(strings.Count(fruits1, "orange"))

	// fmt.Println(strings.HasPrefix(fruits1, "app"))
	// fmt.Println(strings.HasSuffix(fruits1, "le"))
	// fmt.Println(strings.HasSuffix(fruits1, "la"))

	// str5 := "Hello, 123 Go!"
	// re := regexp.MustCompile(`\d+`)
	// matches := re.FindAllString(str5, -1)
	// fmt.Println(matches)

	// fmt.Println(utf8.RuneCountInString(fruits))

	var builder strings.Builder

	builder.WriteString("Hello")
	builder.WriteString(", ")
	builder.WriteString("World")
	builder.WriteRune('!')

	reslt := builder.String()
	fmt.Println(reslt)

	builder.Reset()
	builder.WriteString("World")
	builder.WriteString("of")
	builder.WriteString("Lola")
	newsst := builder.String()
	fmt.Println(newsst)

}
