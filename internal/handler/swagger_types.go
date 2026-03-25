package handler

type SwaggerErrorDetail struct {
	Code    string `json:"code" example:"INVALID_REQUEST" binding:"required"`
	Message string `json:"message" example:"invalid request" binding:"required"`
}

type SwaggerInternalErrorDetail struct {
	Code    string `json:"code" example:"INTERNAL_ERROR" binding:"required"`
	Message string `json:"message" example:"internal server error" binding:"required"`
}

type SwaggerErrorResponse struct {
	Error SwaggerErrorDetail `json:"error" binding:"required"`
}

type SwaggerInternalErrorResponse struct {
	Error SwaggerInternalErrorDetail `json:"error" binding:"required"`
}

type SwaggerTokenResponse struct {
	Token string `json:"token" example:"jwt-token"`
}

type SwaggerInfoResponse struct {
	Status string `json:"status" example:"ok"`
}

type SwaggerDummyLoginRequest struct {
	Role string `json:"role" enums:"admin,user" example:"user" binding:"required"`
}

type SwaggerRegisterRequest struct {
	Email    string `json:"email" format:"email" example:"user@example.com" binding:"required"`
	Password string `json:"password" example:"secret123" binding:"required"`
	Role     string `json:"role" enums:"admin,user" example:"user" binding:"required"`
}

type SwaggerLoginRequest struct {
	Email    string `json:"email" format:"email" example:"user@example.com" binding:"required"`
	Password string `json:"password" example:"secret123" binding:"required"`
}

type SwaggerUser struct {
	ID        string  `json:"id" format:"uuid" binding:"required"`
	Email     string  `json:"email" format:"email" binding:"required"`
	Role      string  `json:"role" enums:"admin,user" binding:"required"`
	CreatedAt *string `json:"createdAt,omitempty" format:"date-time"`
}

type SwaggerRegisterResponse struct {
	User SwaggerUser `json:"user"`
}

type SwaggerRoom struct {
	ID          string  `json:"id" format:"uuid" binding:"required"`
	Name        string  `json:"name" binding:"required"`
	Description *string `json:"description,omitempty"`
	Capacity    *int    `json:"capacity,omitempty"`
	CreatedAt   *string `json:"createdAt,omitempty" format:"date-time"`
}

type SwaggerCreateRoomRequest struct {
	Name        string  `json:"name" example:"Blue Room" binding:"required"`
	Description *string `json:"description,omitempty" example:"Room for team syncs"`
	Capacity    *int    `json:"capacity,omitempty" example:"8"`
}

type SwaggerCreateRoomResponse struct {
	Room SwaggerRoom `json:"room"`
}

type SwaggerListRoomsResponse struct {
	Rooms []SwaggerRoom `json:"rooms"`
}

type SwaggerSchedule struct {
	ID         string `json:"id,omitempty" format:"uuid"`
	RoomID     string `json:"roomId" format:"uuid" binding:"required"`
	DaysOfWeek []int  `json:"daysOfWeek" example:"1,2,3,4,5" binding:"required"`
	StartTime  string `json:"startTime" example:"09:00" binding:"required"`
	EndTime    string `json:"endTime" example:"18:00" binding:"required"`
}

type SwaggerCreateScheduleRequest struct {
	ID         *string `json:"id,omitempty" format:"uuid"`
	RoomID     string  `json:"roomId" format:"uuid" binding:"required"`
	DaysOfWeek []int   `json:"daysOfWeek" example:"1,2,3,4,5" binding:"required"`
	StartTime  string  `json:"startTime" example:"09:00" binding:"required"`
	EndTime    string  `json:"endTime" example:"18:00" binding:"required"`
}

type SwaggerCreateScheduleResponse struct {
	Schedule SwaggerSchedule `json:"schedule"`
}

type SwaggerSlot struct {
	ID     string `json:"id" format:"uuid" binding:"required"`
	RoomID string `json:"roomId" format:"uuid" binding:"required"`
	Start  string `json:"start" format:"date-time" binding:"required"`
	End    string `json:"end" format:"date-time" binding:"required"`
}

type SwaggerListSlotsResponse struct {
	Slots []SwaggerSlot `json:"slots"`
}

type SwaggerCreateBookingRequest struct {
	SlotID               string `json:"slotId" format:"uuid" binding:"required"`
	CreateConferenceLink bool   `json:"createConferenceLink,omitempty"`
}

type SwaggerBooking struct {
	ID             string  `json:"id" format:"uuid" binding:"required"`
	SlotID         string  `json:"slotId" format:"uuid" binding:"required"`
	UserID         string  `json:"userId" format:"uuid" binding:"required"`
	Status         string  `json:"status" enums:"active,cancelled" binding:"required"`
	ConferenceLink *string `json:"conferenceLink,omitempty" format:"uri"`
	CreatedAt      *string `json:"createdAt,omitempty" format:"date-time"`
}

type SwaggerCreateBookingResponse struct {
	Booking SwaggerBooking `json:"booking"`
}

type SwaggerCancelBookingResponse struct {
	Booking SwaggerBooking `json:"booking"`
}

type SwaggerListMyBookingsResponse struct {
	Bookings []SwaggerBooking `json:"bookings"`
}

type SwaggerPagination struct {
	Page     int `json:"page" example:"1"`
	PageSize int `json:"pageSize" example:"20"`
	Total    int `json:"total" example:"100"`
}

type SwaggerListBookingsResponse struct {
	Bookings   []SwaggerBooking  `json:"bookings"`
	Pagination SwaggerPagination `json:"pagination"`
}
