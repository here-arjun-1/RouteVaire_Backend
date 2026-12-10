package mailer

import "net/smtp"

type Mailer struct {
	host string
	port string
	user string
	pass string
	from string
}

func New(host, port, user, pass, from string) *Mailer {
	return &Mailer{host: host, port: port, user: user, pass: pass, from: from}
}

func (m *Mailer) SendOTP(to string, otp string) error {
	auth := smtp.PlainAuth("", m.user, m.pass, m.host)
	msg := "From: " + m.from + "\r\n" +
		"To: " + to + "\r\n" +
		"Subject: RouteVaire verification code\r\n" +
		"\r\n" +
		"Your OTP is " + otp + ". It is valid for 10 minutes.\r\n"
	return smtp.SendMail(m.host+":"+m.port, auth, m.from, []string{to}, []byte(msg))
}
