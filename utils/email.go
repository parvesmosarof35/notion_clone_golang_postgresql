package utils

import (
	"crypto/tls"
	"log"
	"notion-app/config"

	"gopkg.in/gomail.v2"
)

func SendEmail(to string, subject string, body string) {
	m := gomail.NewMessage()
	m.SetHeader("From", config.GetEnv("NODEMAILER_EMAIL", "example@gmail.com"))
	m.SetHeader("To", to)
	m.SetHeader("Subject", subject)
	m.SetBody("text/html", body)

	d := gomail.NewDialer("smtp.gmail.com", 587, config.GetEnv("NODEMAILER_EMAIL", ""), config.GetEnv("NODEMAILER_PASSWORD", ""))
	d.TLSConfig = &tls.Config{InsecureSkipVerify: true}

	if err := d.DialAndSend(m); err != nil {
		log.Println("Could not send email:", err)
	} else {
		log.Println("Email sent successfully to", to)
	}
}
