package main

import (
	"fmt"
	"net/url"
)

func main() {

	rawUrl := "https://example.com:8080/path?query=param#fragment"

	parsedUrl, err := url.Parse(rawUrl)
	if err != nil {
		fmt.Println("Error parsing URL:", err)
		return
	}

	fmt.Println("Scheme: ", parsedUrl.Scheme)
	fmt.Println("Scheme: ", parsedUrl.Host)
	fmt.Println("Scheme: ", parsedUrl.Port())
	fmt.Println("Scheme: ", parsedUrl.Path)
	fmt.Println("Scheme: ", parsedUrl.RawQuery)
	fmt.Println("Scheme: ", parsedUrl.Fragment)

	rawUrl1 := "https://example.com/path?name=John&age=30"

	parsedUrl1, err := url.Parse(rawUrl1)
	if err != nil {
		fmt.Println("Error parsing url: ", err)
		return
	}

	queryParams := parsedUrl1.Query()
	fmt.Println(queryParams)
	fmt.Println("Name: ", queryParams.Get("name"))
	fmt.Println("Age: ", queryParams.Get("age"))

	// Building URL
	baseURL := &url.URL{
		Scheme: "http",
		Host:   "example.com",
		Path:   "/path",
	}

	query := baseURL.Query()
	query.Set("name", "John")
	query.Set("age", "30")
	baseURL.RawQuery = query.Encode()

	fmt.Println("Built URL: ", baseURL.String())

	values := url.Values{}

	// Add key-value pairs
	values.Add("name", "John")
	values.Add("age", "30")
	values.Add("city", "London")
	values.Add("country", "UK")

	encodedQuery := values.Encode()
	fmt.Println(encodedQuery)

	baseURL1 := "https://example.com/search"
	fullUrl := baseURL1 + "?" + encodedQuery

	fmt.Println(fullUrl)

}
