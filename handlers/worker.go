package handlers

import (
	"Real-Time_Bidding_API/database"
	"fmt"
	"log"
	"time"
)

func AuctionCloserWorker() {
	for {
		time.Sleep(time.Second * 10)

		rows, err := database.DB.Query("SELECT id FROM lots WHERE status = 'active' AND end_time <= NOW()")
		if err != nil {
			log.Println("Worker error when searching for lots:", err)
			continue
		}

		for rows.Next() {
			var lotID int

			err = rows.Scan(&lotID)
			if err != nil {
				log.Println("Error scanning lot:", err)
				continue
			}

			_, err = database.DB.Exec("UPDATE lots SET status = 'closed' WHERE id = $1", lotID)
			if err != nil {
				log.Println("Error updating lot:", err)
				continue
			}

			msg := fmt.Sprintf("Auction for lot %d ENDED!", lotID)
			Broadcast <- []byte(msg)
		}

		rows.Close()
	}
}
