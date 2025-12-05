package service

import (
	"fmt"
	"log"
	model "notification/models"

	//"notification/repositories"
	"notification/smtp"
)

type NotificationService struct {
}

func NewNotificationService() *NotificationService {
	return &NotificationService{}
}
func (s *NotificationService) Handle(event model.NotificationEvent) error {
	switch event.NotificationType {

	case "email":

		emailBody := fmt.Sprintf(

			event.Message,
			event.Metadata["token"],
		)

		err := smtp.SendMail(
			event.Target,
			event.Title,
			emailBody,
		)

		if err != nil {
			log.Println("❌ Email send failed:", err)
			return err
		}

		log.Println("📩 Email sent successfully to:", event.Target)

	default:
		log.Println("⚠️ Unsupported notification type:", event.NotificationType)
	}
	return nil
}
