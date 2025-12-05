

package smtp

import (
	"fmt"

	"net/smtp"
	"notification/config"
)

func SendMail(to, subject, message string) error {
	auth := smtp.PlainAuth(
		"",
		config.DefaultConfig.SMTP.Email,
		config.DefaultConfig.SMTP.Password,
		config.DefaultConfig.SMTP.Host,
	)

	// Proper RFC-822 email format
	msg := []byte(
		"To: " + to + "\r\n" +
			"Subject: " + subject + "\r\n" +
			"Content-Type: text/plain; charset=\"UTF-8\"\r\n" +
			"\r\n" +
			message + "\r\n",
	)

	addr := fmt.Sprintf("%s:%d", config.DefaultConfig.SMTP.Host, config.DefaultConfig.SMTP.Port)

	return smtp.SendMail(
		addr,
		auth,
		config.DefaultConfig.SMTP.Email,
		[]string{to},
		msg,
	)
}
