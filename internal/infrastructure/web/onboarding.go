package web

import (
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"peso/internal/application"
	"peso/internal/domain/goal"
	"peso/internal/domain/user"
	"peso/internal/domain/weight"
	"peso/internal/infrastructure/middleware"
)

type onboardingForm struct {
	UserID, Name, InitialWeight, TargetWeight, TargetDate, MinDate, Error string
}

func parseKilograms(raw string) (weight.WeightValue, error) {
	value, err := strconv.ParseFloat(strings.Replace(strings.TrimSpace(raw), ",", ".", 1), 64)
	if err != nil || math.IsNaN(value) {
		return 0, weight.ErrWeightInvalid
	}
	return weight.NewWeightValue(value)
}

func (f onboardingForm) measurements(id user.UserID) (weight.WeightValue, *goal.Goal, string) {
	if message := profileNameError(f.Name); message != "" {
		return 0, nil, message
	}
	first, err := parseKilograms(f.InitialWeight)
	if err != nil {
		return 0, nil, "Inserisci un peso valido tra 10 e 500 kg."
	}
	if f.TargetWeight == "" && f.TargetDate == "" {
		return first, nil, ""
	}
	if f.TargetWeight == "" || f.TargetDate == "" {
		return 0, nil, "Inserisci peso e data dell'obiettivo, oppure lascia entrambi vuoti."
	}
	target, err := parseKilograms(f.TargetWeight)
	if err != nil {
		return 0, nil, "Inserisci un peso desiderato tra 10 e 500 kg."
	}
	date, err := time.Parse(time.DateOnly, f.TargetDate)
	if err != nil || f.TargetDate < f.MinDate {
		return 0, nil, "Scegli una data futura per l'obiettivo."
	}
	day, err := goal.NewTargetDate(date.Year(), int(date.Month()), date.Day())
	if err != nil {
		return 0, nil, "Scegli una data futura per l'obiettivo."
	}
	plan, err := application.PlanGoal(id, first, target, weight.WeightUnitKg, day, "")
	if err == application.ErrSameWeight {
		return 0, nil, "L'obiettivo deve essere diverso dalla prima pesata."
	}
	if err != nil {
		return 0, nil, "Scegli una data più lontana o un obiettivo più vicino al peso iniziale."
	}
	return first, plan, ""
}

func (h *Handlers) Onboarding(w http.ResponseWriter, r *http.Request) {
	u := middleware.UserFromContext(r.Context())
	form := onboardingForm{UserID: u.ID().String(), Name: u.Name(), MinDate: time.Now().AddDate(0, 0, 1).Format(time.DateOnly)}
	if r.Method == "POST" {
		form.Name = strings.TrimSpace(r.PostFormValue("name"))
		form.InitialWeight = r.PostFormValue("initial_weight")
		form.TargetWeight = r.PostFormValue("target_weight")
		form.TargetDate = r.PostFormValue("target_date")
		first, plan, message := form.measurements(u.ID())
		if message == "" {
			if err := h.profiles.CompleteOnboarding(u.ID(), form.Name, first, plan); err != nil {
				writeError(h.logger, w, r, http.StatusInternalServerError, "Impossibile salvare il profilo", err)
				return
			}
			http.Redirect(w, r, "/users/"+url.PathEscape(form.UserID), http.StatusSeeOther)
			return
		}
		form.Error = message
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusBadRequest)
	}
	if err := h.templates.ExecuteTemplate(w, "onboarding.html", form); err != nil {
		writeError(h.logger, w, r, http.StatusInternalServerError, "Template error", err)
	}
}
