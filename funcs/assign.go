package helpers

import (
	"fmt"
	"sort"
	"strings"
)

// add each ant's turns into allturns and expand it if there is no room.
func AddExpand(allTurns [][]string, idx int, turns []string) [][]string {
	for len(allTurns) < idx+len(turns) {
		allTurns = append(allTurns, []string{})
	}
	i := idx
	t := 0
	for i < len(turns)+idx {
		allTurns[i] = append(allTurns[i], turns[t])
		i++
		t++
	}
	return allTurns
}

// Prints input + all ants mouvement.
func PrintMvt(allTurns [][]string, colony string) {
	fmt.Println(colony + "\n")
	for _, turns := range allTurns {
		fmt.Println(strings.Join(turns, " "))
	}
}

// it fill the allturns variable that contains the ants movements.
func MoveAnts(allGroups [][][]string, colony string) {
	bestGroup, assignedAnts := SelectGroup(allGroups)
	allTurns := [][]string{}
	turn := 0
	for len(assignedAnts[0]) > 0 {
		for i := range assignedAnts {
			if len(assignedAnts[i]) == 0 {
				continue
			}
			curr := assignedAnts[i][0]
			turns := []string{}
			for _, room := range bestGroup[i] {
				turns = append(turns, fmt.Sprintf("L%v-%v", curr, room))
			}
			allTurns = AddExpand(allTurns, turn, turns)
			assignedAnts[i] = assignedAnts[i][1:]
		}
		turn++
	}
	PrintMvt(allTurns, colony)
}

// Filters the groups from repeatition and sorts them.
func FilterGroups(groups [][][]string) [][][]string {
	filtered := [][][]string{}
	processedGroup := make(map[string]bool)
	for _, group := range groups {
		sort.Slice(group, func(i, j int) bool {
			return len(group[i]) < len(group[j])
		})
		temp := ""
		for _, path := range group {
			temp += strings.Join(path, "-")
		}
		temp += "-"
		if processedGroup[temp] {
			continue
		}
		filtered = append(filtered, group)
		processedGroup[temp] = true
	}
	return filtered
}

// Splits Ants into paths evenly.
func AssignAnts(group [][]string) [][]int {
	assign := make([][]int, len(group))
	longest := len(group[len(group)-1])
	ant := 0
	antNumber := Ants
	for i, path := range group {
		// fmt.Println(path)
		diff := longest - len(path)
		for diff > 0 {
			ant++
			if antNumber <= 0 {
				break
			}
			assign[i] = append(assign[i], ant)
			diff--
			antNumber--
		}
	}
	ant++
	i := 0
	for ant <= Ants {
		assign[i] = append(assign[i], ant)
		ant++
		i++
		if i == len(assign) {
			i = 0
		}
	}
	return assign
}

// Selects the group with the minimum number of turns.
func SelectGroup(groups [][][]string) ([][]string, [][]int) {
	groups = FilterGroups(groups)

	var allMaxTurns []int

	for _, group := range groups {
		assignedAnts := AssignAnts(group)
		maxTurns := 0
		for i := range group {
			turns := len(group[i]) + len(assignedAnts[i])
			if turns > maxTurns {
				maxTurns = turns
			}
		}
		allMaxTurns = append(allMaxTurns, maxTurns)
	}

	minTurns := allMaxTurns[0]
	idx := 0
	for i, mxt := range allMaxTurns {
		if mxt <= minTurns {
			minTurns = mxt
			idx = i
		}
	}
	return groups[idx], AssignAnts(groups[idx])
}
