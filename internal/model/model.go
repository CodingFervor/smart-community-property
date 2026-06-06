package model

import "time"

type Community struct {
	ID        int64     `json:"id" db:"id"`
	Name      string    `json:"name" db:"name"`
	Address   string    `json:"address" db:"address"`
	City      string    `json:"city" db:"city"`
	TotalUnits int      `json:"total_units" db:"total_units"`
	ManagerID int64     `json:"manager_id" db:"manager_id"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

type Household struct {
	ID           int64  `json:"id" db:"id"`
	CommunityID  int64  `json:"community_id" db:"community_id"`
	BuildingNo   string `json:"building_no" db:"building_no"`
	UnitNo       string `json:"unit_no" db:"unit_no"`
	RoomNo       string `json:"room_no" db:"room_no"`
	OwnerName    string `json:"owner_name" db:"owner_name"`
	OwnerPhone   string `json:"owner_phone" db:"owner_phone"`
	Area         float64 `json:"area" db:"area"` // sq meters
}

type Resident struct {
	ID           int64  `json:"id" db:"id"`
	HouseholdID  int64  `json:"household_id" db:"household_id"`
	Name         string `json:"name" db:"name"`
	Phone        string `json:"phone" db:"phone"`
	Role         string `json:"role" db:"role"` // owner, tenant, family
	FaceImageURL string `json:"face_image_url" db:"face_image_url"`
}

type Bill struct {
	ID           int64     `json:"id" db:"id"`
	HouseholdID  int64     `json:"household_id" db:"household_id"`
	Type         string    `json:"type" db:"type"` // water, electric, gas, property_fee
	Amount       float64   `json:"amount" db:"amount"`
	Period       string    `json:"period" db:"period"` // 2026-06
	Status       string    `json:"status" db:"status"` // unpaid, paid, overdue
	DueDate      time.Time `json:"due_date" db:"due_date"`
	PaidAt       *time.Time `json:"paid_at" db:"paid_at"`
}

type RepairOrder struct {
	ID           int64     `json:"id" db:"id"`
	CommunityID  int64     `json:"community_id" db:"community_id"`
	HouseholdID  int64     `json:"household_id" db:"household_id"`
	Title        string    `json:"title" db:"title"`
	Description  string    `json:"description" db:"description"`
	Images       string    `json:"images" db:"images"` // JSON array
	Type         string    `json:"type" db:"type"` // plumbing, electrical, door, other
	Status       string    `json:"status" db:"status"` // pending, assigned, repairing, done
	AssignedTo   *int64    `json:"assigned_to" db:"assigned_to"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	CompletedAt  *time.Time `json:"completed_at" db:"completed_at"`
}

type VisitorPass struct {
	ID           int64     `json:"id" db:"id"`
	CommunityID  int64     `json:"community_id" db:"community_id"`
	VisitorName  string    `json:"visitor_name" db:"visitor_name"`
	VisitorPhone string    `json:"visitor_phone" db:"visitor_phone"`
	Purpose      string    `json:"purpose" db:"purpose"`
	QRCode       string    `json:"qr_code" db:"qr_code"`
	ValidFrom    time.Time `json:"valid_from" db:"valid_from"`
	ValidTo      time.Time `json:"valid_to" db:"valid_to"`
	Status       string    `json:"status" db:"status"` // valid, used, expired
}

type ParkingSpot struct {
	ID          int64  `json:"id" db:"id"`
	CommunityID int64  `json:"community_id" db:"community_id"`
	SpotNo      string `json:"spot_no" db:"spot_no"`
	Level       int    `json:"level" db:"level"`
	Type        string `json:"type" db:"type"` // fixed, temporary
	OwnerID     *int64 `json:"owner_id" db:"owner_id"`
	Status      string `json:"status" db:"status"` // available, occupied, reserved
}

type Announcement struct {
	ID           int64     `json:"id" db:"id"`
	CommunityID  int64     `json:"community_id" db:"community_id"`
	Title        string    `json:"title" db:"title"`
	Content      string    `json:"content" db:"content"`
	AuthorID     int64     `json:"author_id" db:"author_id"`
	IsTop        bool      `json:"is_top" db:"is_top"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
}

type Vote struct {
	ID          int64     `json:"id" db:"id"`
	CommunityID int64     `json:"community_id" db:"community_id"`
	Title       string    `json:"title" db:"title"`
	Options     string    `json:"options" db:"options"` // JSON array
	EndTime     time.Time `json:"end_time" db:"end_time"`
	Status      string    `json:"status" db:"status"` // active, closed
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

type AccessLog struct {
	ID           int64     `json:"id" db:"id"`
	CommunityID  int64     `json:"community_id" db:"community_id"`
	GateID       string    `json:"gate_id" db:"gate_id"`
	PersonName   string    `json:"person_name" db:"person_name"`
	PersonType   string    `json:"person_type" db:"person_type"` // resident, visitor
	Method       string    `json:"method" db:"method"` // face, qr_code, card
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
}
