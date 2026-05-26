//go:build !solution

package hogwarts

func GetCourseList(prereqs map[string][]string) []string {
	allCourses := map[string]bool{}
	degree := map[string]int{}
	dependency := map[string][]string{}

	for course, preCourses := range prereqs {
		allCourses[course] = true
		degree[course] = len(preCourses)
		for _, preCourse := range preCourses {
			dependency[preCourse] = append(dependency[preCourse], course)
			if !allCourses[preCourse] {
				allCourses[preCourse] = true
			}
		}
	}

	queue := []string{}
	for course := range allCourses {
		if degree[course] == 0 {
			queue = append(queue, course)
		}
	}

	answer := []string{}
	for len(queue) > 0 {
		curentCourse := queue[0]
		queue = queue[1:]
		answer = append(answer, curentCourse)

		for _, dependent := range dependency[curentCourse] {
			degree[dependent]--
			if degree[dependent] == 0 {
				queue = append(queue, dependent)
			}
		}
	}

	if len(answer) != len(allCourses) {
		panic("cyclic")
	}

	return answer
}
