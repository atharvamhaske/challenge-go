package main

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestParseCSV(t *testing.T) {
	a := assert.New(t)
	students := parseCSV("grades.csv")

	a.Equal(30, len(students), "Student list size should be 30")

	fs := Student{"Kaylen", "Johnson", "Duke University", 52, 47, 35, 38}
	a.Equal(fs, students[0], "First student should be Kaylen")

	ls := Student{"Solomon", "Hunter", "Boston University", 45, 62, 32, 58}
	a.Equal(ls, students[29], "Last student should be Solomon")
}

func TestCalculateGrade(t *testing.T) {
	a := assert.New(t)

	gradedStudents := calculateGrade(parseCSV("grades.csv"))

	expScore := []float32{43, 59.25, 53, 58.25, 52.25, 50.75, 54.75, 49.25, 64.75, 43.25, 68.5, 57.75, 68.25, 66.75, 45.5, 45.75, 45.5, 58, 56, 60.25, 61, 62.5, 80.5, 53, 30.75, 57.5, 70.75, 48.5, 60.25, 49.25}
	expGrade := []Grade{C, B, B, B, B, B, B, C, B, C, B, B, B, B, C, C, C, B, B, B, B, B, A, B, F, B, A, C, B, C}

	a.Equal(30, len(gradedStudents), "All students should be graded")
	for i, ss := range gradedStudents {
		a.Equal(expScore[i], ss.FinalScore, "Student %v expected score %v; but got %v", ss.FirstName, expScore[i], ss.FinalScore)
		a.Equal(expGrade[i], ss.Grade, "Student %v expected grade %v; but got %v", ss.FirstName, expGrade[i], ss.Grade)
	}
}

func TestFindOverallTopper(t *testing.T) {
	gradedStudents := calculateGrade(parseCSV("grades.csv"))

	got := findOverallTopper(gradedStudents).Student
	want := Student{"Bernard", "Wilson", "Boston University", 90, 85, 76, 71}

	assert.Equal(t, got, want)
}

func TestFindTopperPerUniversity(t *testing.T) {
	a := assert.New(t)

	tpu := findTopperPerUniversity(calculateGrade(parseCSV("grades.csv")))

	bostonTopper := Student{"Bernard", "Wilson", "Boston University", 90, 85, 76, 71}
	dukeTopper := Student{"Tamara", "Webb", "Duke University", 73, 62, 90, 58}
	unionTopper := Student{"Izayah", "Hunt", "Union College", 29, 78, 41, 85}
	calTopper := Student{"Karina", "Shaw", "University of California", 69, 78, 56, 70}
	floTopper := Student{"Nathan", "Gordon", "University of Florida", 53, 79, 84, 51}

	a.Equal(bostonTopper, tpu["Boston University"].Student, "Boston University topper should be Bernard, but got %v", tpu["Boston University"].FirstName)
	a.Equal(dukeTopper, tpu["Duke University"].Student, "Duke University topper should be Tamara, but got %v", tpu["Duke University"].FirstName)
	a.Equal(unionTopper, tpu["Union College"].Student, "Union College topper should be Izayah, but got %v", tpu["Union College"].FirstName)
	a.Equal(calTopper, tpu["University of California"].Student, "University of California topper should be Karina, but got %v", tpu["University of California"].FirstName)
	a.Equal(floTopper, tpu["University of Florida"].Student, "University of Florida topper should be Nathan, but got %v", tpu["University of Florida"].FirstName)
}
