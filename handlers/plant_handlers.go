package handlers

import (
	"LR5/db"
	"LR5/models"
	"database/sql"
	"html/template"
	"log"
	"net/http"
	"strconv"
)

var tpl = template.Must(template.New("").Funcs(template.FuncMap{
	"mul": func(a, b float64) float64 {
		return a * b
	},
}).ParseGlob("templates/*.html"))

func ListPlants(w http.ResponseWriter, r *http.Request) {
	query := "SELECT id, name, location, capacity_mw, output_mw FROM plants"
	filter := r.URL.Query().Get("location")
	if filter != "" {
		query += " WHERE location = $1"
	}

	var rows *sql.Rows
	var err error
	if filter != "" {
		rows, err = db.DB.Query(query, filter)
	} else {
		rows, err = db.DB.Query(query)
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	plants := []models.Plant{}
	var sum float64
	count := 0
	var maxCapacity float64
	var topPlant models.Plant

	for rows.Next() {
		var p models.Plant
		if err := rows.Scan(&p.ID, &p.Name, &p.Location, &p.CapacityMW, &p.OutputMW); err != nil {
			log.Println(err)
			continue
		}

		sum += p.CapacityMW
		count++

		if p.CapacityMW > maxCapacity {
			maxCapacity = p.CapacityMW
			topPlant = p
		}

		plants = append(plants, p)
	}

	avg := 0.0
	if count > 0 {
		avg = sum / float64(count)
	}

	data := struct {
		Plants      []models.Plant
		AvgCapacity float64
		MaxCapacity float64
		TopPlant    models.Plant
		Filter      string
	}{
		Plants:      plants,
		AvgCapacity: avg,
		MaxCapacity: maxCapacity,
		TopPlant:    topPlant,
		Filter:      filter,
	}

	tpl.ExecuteTemplate(w, "index.html", data)
}

func AddPlantForm(w http.ResponseWriter, r *http.Request) {
	tpl.ExecuteTemplate(w, "add.html", nil)
}

func AddPlant(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	name := r.FormValue("name")
	location := r.FormValue("location")
	capacity, _ := strconv.ParseFloat(r.FormValue("capacity_mw"), 64)
	output, _ := strconv.ParseFloat(r.FormValue("output_mw"), 64)

	_, err := db.DB.Exec("INSERT INTO plants (name, location, capacity_mw, output_mw) VALUES ($1,$2,$3,$4)",
		name, location, capacity, output)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func EditPlantForm(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	row := db.DB.QueryRow("SELECT id, name, location, capacity_mw, output_mw FROM plants WHERE id=$1", id)
	var p models.Plant
	if err := row.Scan(&p.ID, &p.Name, &p.Location, &p.CapacityMW, &p.OutputMW); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	tpl.ExecuteTemplate(w, "edit.html", p)
}

func EditPlant(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	id := r.FormValue("id")
	name := r.FormValue("name")
	location := r.FormValue("location")
	capacity, _ := strconv.ParseFloat(r.FormValue("capacity_mw"), 64)
	output, _ := strconv.ParseFloat(r.FormValue("output_mw"), 64)

	_, err := db.DB.Exec("UPDATE plants SET name=$1, location=$2, capacity_mw=$3, output_mw=$4 WHERE id=$5",
		name, location, capacity, output, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func DeletePlant(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	_, err := db.DB.Exec("DELETE FROM plants WHERE id=$1", id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
