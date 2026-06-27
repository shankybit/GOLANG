package main

import (
	"fmt"
	"time"
)

func main() {
	// current local time

	now := time.Now()
	fmt.Println(now)

	//Specific Time
	specificTime := time.Date(2024, time.July, 30, 12, 0, 0, 0, time.UTC)
	fmt.Println("Specific time: ", specificTime)

	parsedTime, _ := time.Parse("2006-01-02", "2020-05-01")
	parsedTime2, _ := time.Parse("06-01-02", "20-05-01")
	parsedTime3, _ := time.Parse("06-1-2", "20-5-1")
	parsedTime4, _ := time.Parse("06-1-2 15-04", "20-5-1 18-03")
	fmt.Println(parsedTime)
	fmt.Println(parsedTime2)
	fmt.Println(parsedTime3)
	fmt.Println(parsedTime4)

	//Fornatting time
	t := time.Now()
	fmt.Println("Formatted time: ", t.Format("Monday 06-01-02 15-04-05"))

	oneDayLater := t.Add(time.Hour * 24)
	fmt.Println(oneDayLater)
	fmt.Println(oneDayLater.Weekday())

	fmt.Println("Rounded Time: ", t.Round(time.Hour))

	// loc, _ := time.LoadLocation("Asia/Kolkata")
	// t = time.Date(2024, time.July, 8, 14, 16, 40, 00, time.UTC)

	//Convert this to the specific time zone

	// tlocal := t.In(loc)

	// roundedTime := t.Round(time.Hour)
	// roundedTimeLocal := roundedTime.In(loc)

	// fmt.Println("Original Time (UTC): ", t)
	// fmt.Println("Original Time (Local): ", tlocal)
	// fmt.Println("Rounded Time (UTC): ", roundedTime)
	// fmt.Println("Rounded Time (Local): ", roundedTimeLocal)

	fmt.Println("Truncated Time: ", t.Truncate(time.Hour))
	loc, _ := time.LoadLocation("America/New_York")

	//Convert time to location
	tInNY := time.Now().In(loc)
	fmt.Println("New York Time:", tInNY)

	t1 := time.Date(2024, time.July, 4, 12, 0, 0, 0, time.UTC)
	t2 := time.Date(2024, time.July, 4, 18, 0, 0, 0, time.UTC)

	duration := t2.Sub(t1)
	fmt.Println("Duration: ", duration)

	fmt.Println("Is t2 after t1: ", t2.After(t1))
}
