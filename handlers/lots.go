package handlers

import (
	"Real-Time_Bidding_API/database"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"
)

type CreateLotRequest struct {
	Name            string `json:"name"`
	Description     string `json:"description"`
	StartPrice      int    `json:"start_price"`
	DurationMinutes int    `json:"end_time"`
}

type LotResponse struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	Description  string    `json:"description"`
	StartPrice   int       `json:"start_price"`
	CurrentPrice int       `json:"current_price"`
	EndTime      time.Time `json:"end_time"`
}

func CreateLotHandler(w http.ResponseWriter, r *http.Request) {
	var req CreateLotRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Wrong JSON.", http.StatusBadRequest)
		return
	}

	endTime := time.Now().Add(time.Duration(req.DurationMinutes) * time.Minute)

	var newlotID int

	query := "INSERT INTO lots (name, description, start_price, end_time, status) VALUES ($1, $2, $3, $4, `active`) RETURNING id"

	err := database.DB.QueryRow(query, req.Name, req.Description, req.StartPrice, endTime).Scan(&newlotID)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]int{"new_lot_id": newlotID})
}

func GetActiveLotsHandler(w http.ResponseWriter, r *http.Request) {
	query := "SELECT id, name, description, start_price, end_time FROM lots WHERE status = 'active'"

	rows, err := database.DB.Query(query)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	var lots []LotResponse

	for rows.Next() {
		var lot LotResponse

		if err := rows.Scan(&lot.ID, &lot.Name, &lot.Description, &lot.StartPrice, &lot.EndTime); err != nil {
			continue
		}

		lot.StartPrice = lot.CurrentPrice

		redisKey := fmt.Sprintf("lot:%d:price", lot.ID)
		priceStr, err := database.RDB.Get(database.Ctx, redisKey).Result()

		if err == nil {
			if priceInt, err := strconv.Atoi(priceStr); err == nil {
				lot.CurrentPrice = priceInt
			}
		}

		lots = append(lots, lot)
	}
}
