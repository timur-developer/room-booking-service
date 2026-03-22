package handler

import (
	"context"
	"net/http"
	"time"

	"test-backend-1-timur-developer/internal/model"

	"github.com/go-chi/chi/v5"
)

type stubRoomUsecase struct {
	createRoomResult     model.Room
	createRoomErr        error
	listRoomsResult      []model.Room
	listRoomsErr         error
	createScheduleResult model.Schedule
	createScheduleErr    error
	listSlotsResult      []model.Slot
	listSlotsErr         error
	role                 string
	name                 string
	description          *string
	capacity             *int
	scheduleRole         string
	scheduleRoomID       string
	scheduleDaysOfWeek   []int
	scheduleStartTime    string
	scheduleEndTime      string
	listSlotsRoomID      string
	listSlotsDate        time.Time
}

func (s *stubRoomUsecase) CreateRoom(_ context.Context, role, name string, description *string, capacity *int) (model.Room, error) {
	s.role = role
	s.name = name
	s.description = description
	s.capacity = capacity

	if s.createRoomErr != nil {
		return model.Room{}, s.createRoomErr
	}

	return s.createRoomResult, nil
}

func (s *stubRoomUsecase) ListRooms(_ context.Context) ([]model.Room, error) {
	if s.listRoomsErr != nil {
		return nil, s.listRoomsErr
	}

	return s.listRoomsResult, nil
}

func (s *stubRoomUsecase) CreateSchedule(
	_ context.Context,
	role, roomID string,
	daysOfWeek []int,
	startTime, endTime string,
) (model.Schedule, error) {
	s.scheduleRole = role
	s.scheduleRoomID = roomID
	s.scheduleDaysOfWeek = append([]int(nil), daysOfWeek...)
	s.scheduleStartTime = startTime
	s.scheduleEndTime = endTime

	if s.createScheduleErr != nil {
		return model.Schedule{}, s.createScheduleErr
	}

	return s.createScheduleResult, nil
}

func (s *stubRoomUsecase) ListAvailableSlots(_ context.Context, roomID string, date time.Time) ([]model.Slot, error) {
	s.listSlotsRoomID = roomID
	s.listSlotsDate = date

	if s.listSlotsErr != nil {
		return nil, s.listSlotsErr
	}

	return s.listSlotsResult, nil
}

func withRoomIDParam(req *http.Request, roomID string) *http.Request {
	routeCtx := chi.NewRouteContext()
	routeCtx.URLParams.Add("roomId", roomID)

	return req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, routeCtx))
}
