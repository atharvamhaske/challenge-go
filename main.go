package main

import (
	"encoding/csv"
	"os"
	"strconv"
)

type Grade string

const (
	A Grade = "A"
	B Grade = "B"
	C Grade = "C"
	F Grade = "F"
)

type Student struct {
	FirstName      string
	LastName       string
	UniversityName string
	Test1Score     int
	Test2Score     int
	Test3Score     int
	Test4Score     int
}

type StudentStat struct {
	Student
	FinalScore float32
	Grade
}

func parseCSV(filePath string) []Student {
	f, err := os.Open(filePath)
	if err != nil {
		panic(err)
	}
	defer f.Close()

	reader := csv.NewReader(f)
	records, err := reader.ReadAll()

	if err != nil {
		panic(err.Error())
	}

	studentsArr := make([]Student, 0, len(records))

	for _, val := range records {

		t1, _ := strconv.Atoi(val[3])
		t2, _ := strconv.Atoi(val[4])
		t3, _ := strconv.Atoi(val[5])
		t4, _ := strconv.Atoi(val[6])

		studentsArr = append(studentsArr, Student{
			FirstName:      val[0],
			LastName:       val[1],
			UniversityName: val[2],
			Test1Score:     t1,
			Test2Score:     t2,
			Test3Score:     t3,
			Test4Score:     t4,
		})
	}

	return studentsArr
}

func calculateGrade(students []Student) []StudentStat {
	studentsStatArr := make([]StudentStat, 0, 30)

	for _, val := range students {
		avg := func(s Student) float32 {
			return float32(s.Test1Score+s.Test2Score+s.Test3Score+s.Test4Score) / 4
		}
		var grade Grade
		finalScore := avg(val)
		switch {
		case finalScore < 35:
			grade = F
		case finalScore >= 35 && finalScore < 50:
			grade = C
		case finalScore >= 50 && finalScore < 70:
			grade = B
		default:
			grade = A
		}

		stats := StudentStat{
			Student:    val,
			FinalScore: finalScore,
			Grade:      grade,
		}

		studentsStatArr = append(studentsStatArr, stats)
	}
	return studentsStatArr
}

func findOverallTopper(gradedStudents []StudentStat) StudentStat {
	top := gradedStudents[0]

	for _, v := range gradedStudents {
		if v.FinalScore > top.FinalScore {
			top = v
		}
	}
	return top
}

func findTopperPerUniversity(gs []StudentStat) map[string]StudentStat {
	result := make(map[string]StudentStat)

	for _, v := range gs {
		u := v.UniversityName
		if curr, ok := result[u]; !ok || v.FinalScore > curr.FinalScore {
			result[u] = v
		}
	}
	return result
}
//skip first index from csv as it contains table structure for the csv only 