package handlers

import (
	"Real-Time_Bidding_API/database"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

type BidRequest struct {
	LotID  int `json:"lot_id"`
	Amount int `json:"amount"`
}

func MakeBidHandler(w http.ResponseWriter, r *http.Request) {

	userIDFloat, ok := r.Context().Value(UserIDKey).(float64)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	userID := int(userIDFloat)

	var req BidRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Error JSON", http.StatusBadRequest)
		return
	}

	tx, err := database.DB.Begin()
	if err != nil {
		http.Error(w, "Error server.", http.StatusInternalServerError)
		return
	}

	defer tx.Rollback()

	var currentPrice int

	err = tx.QueryRow(`SELECT COALESCE(
				(SELECT MAX(amount) FROM bids WHERE lot_id = lots.id),
       			start_price
			)
			FROM lots
			WHERE id = $1 AND status = 'active' AND end_time > NOW()
			FOR UPDATE`, req.LotID).Scan(&currentPrice)
	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "Bid not found", http.StatusNotFound)
			return
		} else {
			http.Error(w, "Error database.", http.StatusInternalServerError)
			return
		}
	}

	if req.Amount <= currentPrice {
		http.Error(w, "Your bid must be higher than the current price", http.StatusNotFound)
		return
	}

	_, err = tx.Exec(`INSERT INTO bids (user_id, lot_id, amount)
							VALUES ($1, $2, $3)`, userID, req.LotID, req.Amount)
	if err != nil {
		http.Error(w, "Could not place a bet.", http.StatusInternalServerError)
		return
	}

	if err := tx.Commit(); err != nil {
		http.Error(w, "Error while saving.", http.StatusInternalServerError)
		return
	}

	redisKey := fmt.Sprintf("lot:%d:price", req.LotID)

	err = database.RDB.Set(r.Context(), redisKey, req.Amount, 0).Err()
	if err != nil {
		log.Println("ATTENTION: Failed to update Redis cache for the lot", req.LotID, err)
	}

	textMsg := fmt.Sprintf("Lot %d: new maximum bid %d cents!", req.LotID, req.Amount)
	Broadcast <- []byte(textMsg)

	w.WriteHeader(http.StatusCreated)
	w.Write([]byte("Bid successfully accepted!"))
}
