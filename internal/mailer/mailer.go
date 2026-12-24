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

func (m *Mailer) SendInvite(to, orgName, role, code string) error {
	auth := smtp.PlainAuth("", m.user, m.pass, m.host)
	msg := "From: " + m.from + "\r\n" +
		"To: " + to + "\r\n" +
		"Subject: RouteVaire organization invite\r\n" +
		"\r\n" +
		"You are invited to join " + orgName + " as " + role + ".\r\n" +
		"Your invite code is " + code + "\r\n" +
		"It is valid for 7 days.\r\n"
	return smtp.SendMail(m.host+":"+m.port, auth, m.from, []string{to}, []byte(msg))
}
