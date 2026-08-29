package trainings

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	Steps int
	TrainingType string
	Duration time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	data := make([]string, 0)
	var steps int
	var duration time.Duration

	data = strings.Split(datastring, ",")
	if len(data) != 3{
		return fmt.Errorf("incorrect data parsing")
	}
	steps, err = strconv.Atoi(data[0])
	if err != nil{
		return fmt.Errorf("cannot convert str to int: %w", err)
	}
	duration, err = time.ParseDuration(data[2])
	if err != nil{
		return fmt.Errorf("cannot convert str to time.Duration: %w", err)
	}

	if steps <= 0 || duration <= time.Duration(0){
		return fmt.Errorf("invalid steps or duration data")
	}

	t.Steps = steps
	t.TrainingType = data[1]
	t.Duration = duration
	return nil
}

func (t Training) ActionInfo() (string, error) {
	distance := spentenergy.Distance(t.Steps, t.Personal.Height)
	speed := spentenergy.MeanSpeed(t.Steps, t.Personal.Height, t.Duration)
	var callories float64
	var err error
	switch t.TrainingType{
		case "Бег": callories, err = spentenergy.RunningSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
					if err != nil{
						return "", fmt.Errorf("unable to calculate: %w", err)
					}
		case "Ходьба": callories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
					if err != nil{
						return "", fmt.Errorf("unable to calculate: %w", err)
					}
		default: return "", fmt.Errorf("неизвестный тип тренировки")
	}
	str := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, t.Duration.Hours(), distance, speed, callories)
	return str, nil
}
