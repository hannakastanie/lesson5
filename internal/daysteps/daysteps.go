package daysteps

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	Steps int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	data := make([]string, 0)
        var steps int
        var duration time.Duration

        data = strings.Split(datastring, ",")
        if len(data) != 2{
                return fmt.Errorf("incorrect data parsing")
        }
        steps, err = strconv.Atoi(data[0])
        if err != nil{
                return fmt.Errorf("cannot convert str to int: %w", err)
        }
        if steps <= 0{
                return fmt.Errorf("invalid number of steps")
        }
        duration, err = time.ParseDuration(data[1])
        if err != nil{
                return fmt.Errorf("cannot convert str to time.Duration: %w", err)
        }
        if duration <= time.Duration(0){
                return fmt.Errorf("invalid time")
        }
        ds.Steps = steps
        ds.Duration = duration
        return nil

}

func (ds DaySteps) ActionInfo() (string, error) {
	if ds.Steps <= 0 || ds.Personal.Height <= 0 || ds.Personal.Weight <= 0 || ds.Duration <= time.Duration(0){
                return "", fmt.Errorf("wrong imput data")
        }
        distance := spentenergy.Distance(ds.Steps, ds.Personal.Height)
        callories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Personal.Weight, ds.Personal.Height, ds.Duration)
        if err != nil{
		return "", fmt.Errorf("wrong callories data: %w", err)
	}
	str := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, distance, callories)
        return str, nil

}
