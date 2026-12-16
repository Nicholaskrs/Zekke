package svc

import (
	"context"
	"net/http"
	logger2 "template-go/core/telemetry/logger"
	userSvc "template-go/modules/user/svc"
	"template-go/util/firebase"

	"firebase.google.com/go/v4/messaging"
)

type NotificationServiceImpl struct {
	firebaseClient firebase.Sender
	userService    userSvc.UserService
	logger         logger2.Logger
}

func NewNotificationService(
	firebaseClient firebase.Sender,
	userService userSvc.UserService,
) NotificationService {
	return &NotificationServiceImpl{
		firebaseClient: firebaseClient,
		userService:    userService,
		logger:         logger2.NewZerologLogger("NotificationService"),
	}
}

func (service *NotificationServiceImpl) SendPushNotification(ctx context.Context, in *SendPushNotificationIn) *SendPushNotificationOut {
	resp := &SendPushNotificationOut{}
	service.logger.Info(in.Trace).Msg("Send Push Notification")
	if in.Title == "" {
		service.logger.Warn(in.Trace).Msg("Title is empty")
		resp.ErrorMessage = "Title is empty"
		resp.ErrorCode = http.StatusUnprocessableEntity
		return resp
	}
	if in.Body == "" {
		service.logger.Warn(in.Trace).Msg("Body is empty")
		resp.ErrorMessage = "Body is empty"
		resp.ErrorCode = http.StatusUnprocessableEntity
		return resp
	}
	if in.UserID == 0 {
		service.logger.Warn(in.Trace).Msg("UserID is empty")
		resp.ErrorMessage = "UserID is empty"
		resp.ErrorCode = http.StatusUnprocessableEntity
		return resp
	}

	getFcmTokenOut := service.userService.GetUserFcmToken(ctx, &userSvc.GetUserFcmTokenIn{
		Trace:  in.Trace,
		UserID: in.UserID,
	})

	if getFcmTokenOut.Success == false {
		resp.ErrorMessage = getFcmTokenOut.ErrorMessage
		resp.ErrorCode = getFcmTokenOut.ErrorCode
		return resp
	}
	tokens := getFcmTokenOut.FcmTokens
	shouldRemovedTokens := []string{}
	for _, token := range tokens {
		_, err := service.firebaseClient.Send(ctx, in.Title, in.Body, in.Data, token.FcmToken)
		if err != nil {
			if messaging.IsUnregistered(err) == true {
				shouldRemovedTokens = append(shouldRemovedTokens, token.FcmToken)
			}
		}
	}

	if len(shouldRemovedTokens) != 0 {
		removeFcmTokenOut := service.userService.DeleteFcmTokenBulk(ctx, &userSvc.DeleteFcmTokenBulkIn{
			Trace:  in.Trace,
			UserID: in.UserID,
			Tokens: shouldRemovedTokens,
		})
		if removeFcmTokenOut.Success == false {
			resp.ErrorMessage = removeFcmTokenOut.ErrorMessage
			resp.ErrorCode = removeFcmTokenOut.ErrorCode
			return resp
		}
	}

	resp.Success = true
	return resp
}
