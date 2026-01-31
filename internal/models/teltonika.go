package models

import (
	"time"
)

type TeltonikaRecord struct {
	Timestamp  time.Time
	Priority   byte
	Longitude  float64
	Latitude   float64
	Altitude   int16
	Angle      uint16
	Satellites byte
	Speed      uint16
	IOElements map[uint16]interface{}
}

type TeltonikaPacket struct {
	IMEI    string
	Records []TeltonikaRecord
}

type TeltonikaLog struct {
	ID        int64                  `json:"id"`
	IMEI      string                 `json:"imei"`
	Timestamp time.Time              `json:"timestamp"`
	Priority  int                    `json:"priority"`
	Longitude float64                `json:"longitude"`
	Latitude  float64                `json:"latitude"`
	Altitude  int                    `json:"altitude"`
	Angle     int                    `json:"angle"`
	Satellites int                   `json:"satellites"`
	Speed     int                    `json:"speed"`
	IOData    map[string]interface{} `json:"io_data"`
	CreatedAt time.Time              `json:"created_at"`
}
