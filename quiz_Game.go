package main

import (
	"fmt"
	"os"
	"bufio"
	"math/rand"
	"strings"
	"time"
)

const numOfQuestions = 10// number of questions that will be slected
const timeNeeded = 60// time of the entire exam in number of seconds 

func main() {
	correctAns, wrongAns := 0, 0
	var quesAndAns map[string]string = makeMap()
	if quesAndAns == nil {
		return
	}
	var questionList [numOfQuestions]string = randomize(quesAndAns)
	var answerList = [numOfQuestions]string{}
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Printf("This is a Science quiz. Answer %d questions in %d seconds. Are you ready?\n", numOfQuestions, timeNeeded)
	fmt.Print("Type 'y' or 'Y' for yes and 'n' or 'N' for no: ")
	scanner.Scan()
	input := scanner.Text()
	for input != "y" && input != "Y" && input != "n" && input != "N" {
		fmt.Print("Invalid Input. Type 'y' or 'Y' for yes and 'n' or 'N' for no: ")
		scanner.Scan()
		input = scanner.Text()
	}
	if input=="n"||input=="N"{
		fmt.Print("Let's postpone the quiz then.\n")
		return
	}
	fmt.Println()
	timeLimit := timeNeeded*time.Second
	inputChan1 := make(chan [numOfQuestions]string)
	
	go func(){// thread which asks questions
		for i:= 0; i < numOfQuestions;i++{
			fmt.Print(questionList[i])
			reader := bufio.NewReader(os.Stdin)
			input, _ := reader.ReadString('\n')
			input = strings.TrimSpace(input)
			answerList[i] = input
		}
		inputChan1 <- answerList
	}()
	
	select{// checks which thread finishes first
	case answer := <-inputChan1:
		for i := 0; i < numOfQuestions; i ++ {
			if strings.ToLower(quesAndAns[questionList[i]]) == strings.ToLower(answer[i]){
				correctAns ++
			} else {
				wrongAns ++
			}
		}
		fmt.Printf("You got %d questions correct and %d questions wrong\n",correctAns, wrongAns)
	case <-time.After(timeLimit):
		for i := 0; i < numOfQuestions; i ++ {
			if strings.ToLower(quesAndAns[questionList[i]]) == strings.ToLower(answerList[i]){
				correctAns ++
			} else {
				wrongAns ++
			}
		}
		fmt.Printf("\nYou got %d questions correct and %d questions wrong\n",correctAns, wrongAns)
	}
}

//takes the map of questions and answers and creates a new string array of random order containing questions
func randomize(data map[string]string) [numOfQuestions]string {
	// Collect all keys from the map into a slice
	allKeys := make([]string, 0, len(data))
	for k := range data {
		allKeys = append(allKeys, k)
	}

	// Shuffle all keys
	rand.Shuffle(len(allKeys), func(i, j int) {
		allKeys[i], allKeys[j] = allKeys[j], allKeys[i]
	})

	// Pick the first numOfQuestions keys from the shuffled slice
	var keys [numOfQuestions]string
	for i := 0; i < numOfQuestions; i++ {
		keys[i] = allKeys[i]
	}
	return keys
}

// makes a hashmap with questions and answers from the file
func makeMap() map[string]string {
	quesAndAns := make(map[string]string)
	file, err := os.Open("problems.csv")
	if err != nil{
		fmt.Print("Unfortunately, the code is not able to access the questions.\n")
		return nil
	}
	defer file.Close()
	
	scanner := bufio.NewScanner(file)
	
	for scanner.Scan() {
		line := scanner.Text()
		indexOfComma := strings.Index(line, ",")
		quesAndAns[line[:indexOfComma]] = line[indexOfComma+1:] //makes before comma as the key and after the comma as the value of the key of the hashmap
	}
	return quesAndAns
}
