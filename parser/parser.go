package parser

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/geziyor/geziyor"
	"github.com/geziyor/geziyor/client"
)

var daylist = []string{"Понедельник", "Вторник", "Среда", "Четверг", "Пятница"}

type Institution struct {
	Name    string
	Coursec []Course
}

type Course struct {
	Number  int
	Streams []Stream
}

type Stream struct {
	Name   string
	Groups []Group
}

type Group struct {
	Name      string
	Link      string
	Scheduele Scheduele
}

type Scheduele struct {
	Weeks []Week
}

type Week struct {
	Number   int
	Weekdays []WeekDay
}

type WeekDay struct {
	Name    string
	Lessons []Lesson
}

type Lesson struct {
	Position int
	Type     string
	Name     string
	Teachers []string
	Places   []string
}

type Parser struct {
	Name string
}

func NewLesson(position int, typeOfLesson string, name string, teachers []string, place []string) (Lesson, error) {
	typeOfLesson = strings.TrimSpace(typeOfLesson)
	name = strings.TrimSpace(name)
	var trimmedTeachers []string
	for _, value := range teachers {
		value = strings.TrimSpace(value)
		trimmedTeachers = append(trimmedTeachers, value)
	}
	retLesson := Lesson{position, typeOfLesson, name, teachers, place}
	if typeOfLesson == "" {
		return retLesson, errors.New("Wrong type of lesson")
	}
	if name == "" {
		return retLesson, errors.New("Wrong name of lesson")
	}
	return retLesson, nil
}

func NewParser(name string) Parser {
	return Parser{name}
}

func (lesson *Lesson) Serialize() string {
	var retString string
	retString += "Position is " + strconv.Itoa(lesson.Position) + "\n"
	retString += "Type of lesson is " + lesson.Type
	retString += "Name of lesson is " + lesson.Name
	retString += "Teachers are: \n"
	for index, name := range lesson.Teachers {
		retString += strconv.Itoa(index+1) + " " + name + "\n"
	}
	retString += "Places of Lesson are: \n"
	for index, name := range lesson.Places {
		retString += strconv.Itoa(index+1) + " " + name
	}
	return retString
}

func (day WeekDay) Serialize() string {
	retString := day.Name + ": \n"
	for _, value := range day.Lessons {
		retString += value.Serialize() + "\n"
	}
	return retString
}

func LessonFromCell(position int, q *goquery.Selection) (Lesson, error) {
	typeOfLesson := q.Find(".timetable__grid-text_gray").Text()
	linesOfName := strings.Split(q.Find(".timetable__grid-day-lesson").Text(), "\n")
	var nameOfLesson string
	if len(linesOfName) == 4 {
		nameOfLesson = strings.TrimSpace(linesOfName[2])
	}
	var mb2 []*goquery.Selection
	q.Find(".mb-2").Each(func(i int, q *goquery.Selection) {
		mb2 = append(mb2, q)
	})
	var teachersMb2, placeMb2 *goquery.Selection
	for _, value := range mb2 {
		if value.Find(".icon-location").Text() != "" {
			placeMb2 = value
		}
		if value.Find(".icon-academic-cap").Text() != "" {
			teachersMb2 = value
		}
	}
	var splittedLines []string
	if teachersMb2 != nil {
		splittedLines = strings.Split(teachersMb2.Text(), "\n")
	}
	var teachersOfLesson []string
	for _, value := range splittedLines {
		value = strings.TrimSpace(value)
		if value != "" {
			teachersOfLesson = append(teachersOfLesson, value)
		}
	}
	var places []string
	if placeMb2 != nil {
		tempArr := strings.Split(placeMb2.Text(), "\n")
		for _, value := range tempArr {
			value = strings.TrimSpace(value)
			if value != "" {
				places = append(places, value)
			}
		}
	}
	return NewLesson(position, typeOfLesson, nameOfLesson, teachersOfLesson, places)
}

func ParseTimetablePage(link string) Scheduele {
	link = ""
	var scheduele Scheduele
	geziyor.NewGeziyor(&geziyor.Options{
		StartURLs:         []string{link},
		ParseFunc:         func(f *geziyor.Geziyor, r *client.Response) { scheduele = timetableScraper(r) },
		RobotsTxtDisabled: true,
	}).Start()
	return scheduele
}
func timetableScraper(r *client.Response) Scheduele {
	var fstWeek Week
	fstWeek.Number = 1
	var sndWeek Week
	fstWeek.Number = 2
	for index := range 5 {
		fstWeek.Weekdays = append(fstWeek.Weekdays, WeekDay{daylist[index], []Lesson{}})
		sndWeek.Weekdays = append(sndWeek.Weekdays, WeekDay{daylist[index], []Lesson{}})
	}
	r.HTMLDoc.Find("#week-1").Find("tr").Each(func(indexPair int, q *goquery.Selection) {
		q.Find("td").Each(func(i int, s *goquery.Selection) {
			day := i - 1
			lesson, err := LessonFromCell(indexPair%6, s)
			if err == nil {
				fstWeek.Weekdays[day].Lessons = append(fstWeek.Weekdays[day].Lessons, lesson)
			}
		})
	})
	r.HTMLDoc.Find("#week-2").Find("tr").Each(func(indexPair int, q *goquery.Selection) {
		q.Find("td").Each(func(i int, s *goquery.Selection) {
			day := i - 1
			lesson, err := LessonFromCell(indexPair%6, s)
			if err == nil {
				sndWeek.Weekdays[day].Lessons = append(sndWeek.Weekdays[day].Lessons, lesson)
			}
		})
	})
	return Scheduele{[]Week{fstWeek, sndWeek}}
}

func (pars *Parser) ParseInstitutionPage(link string) []Institution {
	var Institutions []Institution
	geziyor.NewGeziyor(&geziyor.Options{
		StartURLs:         []string{link},
		ParseFunc:         func(f *geziyor.Geziyor, r *client.Response) { Institutions = instituonsScraper(f, r) },
		RobotsTxtDisabled: true,
	}).Start()
	return Institutions
}

func scrapeGroups(q *goquery.Selection) []Group {
	var groups []Group
	if q.Find(".dropdown-menu").Text() == "" {
		name := q.Text()
		name = strings.TrimSpace(name)
		fmt.Println("GROUP NAME IS " + name)
		a := q.Find("a")
		fmt.Println("AMOUNT OF LINKS " + strconv.Itoa(a.Length()))
		link, exists := a.Attr("href")
		link = "https://rut-miit.ru" + strings.TrimSpace(link)
		if exists {
			sched := ParseTimetablePage(link)
			groups = append(groups, Group{name, link, sched})
		} else {
			fmt.Println("AHTOONG")
		}
	} else {
		a := q.Find(".dropdown-item")
		a.Each(func(index int, q *goquery.Selection) {
			name := q.Text()
			name = strings.TrimSpace(name)
			link, err := q.Attr("href")
			link = "https://rut-miit.ru" + strings.TrimSpace(link)
			if err {
				sched := ParseTimetablePage(link)
				name = strings.Trim(name, " \n")
				groups = append(groups, Group{name, link, sched})
			}
		})
	}
	return groups
}

func scrapeStreams(q *goquery.Selection) []Stream {
	var streams []Stream
	streamsQuery := q.Find(".timetable-url")
	streamsQuery.Each(func(index int, g *goquery.Selection) {
		name := g.Text()
		name = strings.TrimSpace(name)
		groups := scrapeGroups(g)
		fmt.Println("LEN OF GROUP IS " + strconv.Itoa(len(groups)))
		streams = append(streams, Stream{name, groups})
	})
	return streams
}

func scrapeCourses(q *goquery.Selection) []Course {
	var cources []Course
	courseLine := q.Find(".text-form__item-description")
	courseLine.Each(func(index int, g *goquery.Selection) {
		streams := scrapeStreams(g)
		cources = append(cources, Course{index, streams})
	})
	return cources
}

func instituonsScraper(g *geziyor.Geziyor, r *client.Response) []Institution {
	var retInstitutions []Institution
	r.HTMLDoc.Find(".info-block_collapse").Each(func(index int, q *goquery.Selection) {
		name := q.Find(".info-block__header-text").Text()
		cources := scrapeCourses(q.Find(".link-list"))
		retInstitutions = append(retInstitutions, Institution{name, cources})
	})
	return retInstitutions
}
