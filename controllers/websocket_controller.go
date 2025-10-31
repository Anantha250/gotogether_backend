package controllers

import (
	"Softdev_Backend/models"
	"context"
	"encoding/json"
	"time"

	"github.com/gofiber/contrib/websocket"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type WebSocketController struct {
	db  *gorm.DB
	rdc *redis.Client
	ctx context.Context
}

func (wsc *WebSocketController) DriverSocket(c *websocket.Conn) {
	defer c.Close()
	tripID := c.Query("trip_id")
	// driverID := c.Locals("user_id").(uint)

	// defer c.Close()

	if tripID == "" {
		c.WriteMessage(websocket.TextMessage, []byte("error: trip_id is required"))
		return
	}

	// selectedTrip := &models.Trip{}
	// if err := wsc.db.Where("id = ?", tripID).First(selectedTrip).Error; err != nil {
	// 	c.WriteMessage(websocket.TextMessage, []byte("error: Trip not found"))
	// 	return
	// }

	// if selectedTrip.DriverID != driverID {
	// 	c.WriteMessage(websocket.TextMessage, []byte("error: You are not the driver of this trip"))
	// 	return
	// }

	// Basic heartbeat
	_ = c.SetReadDeadline(time.Now().Add(60 * time.Second))
	c.SetPongHandler(func(string) error {
		_ = c.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	for {
		_, msg, err := c.ReadMessage()
		if err != nil {
			return
		}

		var upd models.DriverUpdate
		if err := json.Unmarshal(msg, &upd); err != nil {
			continue
		}

		// Reset the read deadline after each successful message
		_ = c.SetReadDeadline(time.Now().Add(60 * time.Second))

		// Write to Redis (pipeline = fast)
		_, _ = wsc.rdc.Pipelined(wsc.ctx, func(p redis.Pipeliner) error {
			// Geo index
			p.GeoAdd(wsc.ctx, "geo:drivers", &redis.GeoLocation{
				Longitude: upd.Lng, Latitude: upd.Lat,
			})
			// Snapshot with TTL
			p.HSet(wsc.ctx, tripID, map[string]interface{}{
				"lat": upd.Lat, "lng": upd.Lng, "tripId": upd.TripID,
			})
			p.Expire(wsc.ctx, tripID, 120*time.Second)

			// Fan-out via Pub/Sub
			b, _ := json.Marshal(upd)
			p.Publish(wsc.ctx, tripID, b)

			return nil
		})
	}
}

func (wsc *WebSocketController) PassengerSocket(c *websocket.Conn) {
	defer c.Close()
	tripID := c.Query("trip_id")

	if tripID == "" {
		c.WriteMessage(websocket.TextMessage, []byte("error: trip_id is required"))
		return
	}
	// passengerID := c.Locals("user_id").(uint)

	// tripIDuint64, err := strconv.ParseUint(tripID, 10, 64)

	// if err != nil {
	// 	c.WriteMessage(websocket.TextMessage, []byte("error: invalid trip_id"))
	// 	return
	// }

	// tripIDuint := uint(tripIDuint64)

	// selected_reservation := &models.Reservation{}
	// if err := wsc.db.Where("id = ? AND user_id = ?", tripIDuint, passengerID).First(selected_reservation).Error; err != nil {
	// 	c.WriteMessage(websocket.TextMessage, []byte("error: You are not the passenger of this trip"))
	// 	return
	// }

	pubsub := wsc.rdc.Subscribe(wsc.ctx, tripID)
	ch := pubsub.Channel()
	defer pubsub.Close()
	for {
		select {
		case m := <-ch:
			if m == nil {
				return
			}
			if err := c.WriteMessage(websocket.TextMessage, []byte(m.Payload)); err != nil {
				return
			}
		case <-time.After(45 * time.Second):
			// Keepalive ping
			if err := c.WriteControl(websocket.PingMessage, []byte{}, time.Now().Add(5*time.Second)); err != nil {
				return
			}
		}
	}
}

func NewWebSocketController(db *gorm.DB, rdc *redis.Client) *WebSocketController {
	return &WebSocketController{
		db:  db,
		rdc: rdc,
		ctx: context.Background(),
	}
}
