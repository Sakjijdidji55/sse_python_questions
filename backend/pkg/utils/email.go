package utils

import (
	"fmt"
	"math/rand"
	"strconv"
	"time"

	"gopkg.in/gomail.v2"
	"sysu-question-platform/internal/config"
)

// EmailSender 邮件发送器
type EmailSender struct {
	dialer *gomail.Dialer
	from   string
}

// NewEmailSender 创建邮件发送器
func NewEmailSender() *EmailSender {
	cfg := config.AppConfig.Email
	dialer := gomail.NewDialer(cfg.SMTPHost, cfg.SMTPPort, cfg.Username, cfg.Password)
	
	return &EmailSender{
		dialer: dialer,
		from:   cfg.FromEmail,
	}
}

// SendVerificationCode 发送验证码邮件
func (es *EmailSender) SendVerificationCode(to, code string) error {
	subject := "中山大学刷题平台 - 邮箱验证码"
	body := fmt.Sprintf(`
		<html>
		<body>
			<h2>邮箱验证码</h2>
			<p>您好！</p>
			<p>您的验证码是：<strong style="color: #1E50B3; font-size: 18px;">%s</strong></p>
			<p>验证码有效期为5分钟，请及时使用。</p>
			<p>如果这不是您的操作，请忽略此邮件。</p>
			<br>
			<p>此邮件由系统自动发送，请勿回复。</p>
			<p>中山大学刷题平台</p>
		</body>
		</html>
	`, code)

	return es.sendEmail(to, subject, body)
}

// SendPasswordResetEmail 发送密码重置邮件
func (es *EmailSender) SendPasswordResetEmail(to, resetURL string) error {
	subject := "中山大学刷题平台 - 密码重置"
	body := fmt.Sprintf(`
		<html>
		<body>
			<h2>密码重置</h2>
			<p>您好！</p>
			<p>您申请重置密码，请点击下方链接进行密码重置：</p>
			<p><a href="%s" style="color: #1E50B3;">重置密码</a></p>
			<p>链接有效期为30分钟，请及时处理。</p>
			<p>如果这不是您的操作，请忽略此邮件。</p>
			<br>
			<p>此邮件由系统自动发送，请勿回复。</p>
			<p>中山大学刷题平台</p>
		</body>
		</html>
	`, resetURL)

	return es.sendEmail(to, subject, body)
}

// SendWelcomeEmail 发送欢迎邮件
func (es *EmailSender) SendWelcomeEmail(to, username string) error {
	subject := "欢迎加入中山大学刷题平台！"
	body := fmt.Sprintf(`
		<html>
		<body>
			<h2>欢迎加入中山大学刷题平台！</h2>
			<p>亲爱的 %s：</p>
			<p>恭喜您成功注册中山大学刷题平台！</p>
			<p>在这里，您可以：</p>
			<ul>
				<li>练习海量编程题目</li>
				<li>参与校内编程竞赛</li>
				<li>查看学习进度和排名</li>
				<li>与同学互动交流</li>
			</ul>
			<p>现在就开始您的编程之旅吧！</p>
			<p><a href="http://localhost:3000" style="color: #1E50B3;">立即开始刷题</a></p>
			<br>
			<p>祝您学习愉快！</p>
			<p>中山大学刷题平台</p>
		</body>
		</html>
	`, username)

	return es.sendEmail(to, subject, body)
}

// sendEmail 发送邮件的内部方法
func (es *EmailSender) sendEmail(to, subject, body string) error {
	m := gomail.NewMessage()
	m.SetHeader("From", es.from)
	m.SetHeader("To", to)
	m.SetHeader("Subject", subject)
	m.SetBody("text/html", body)

	return es.dialer.DialAndSend(m)
}

// GenerateVerificationCode 生成验证码
func GenerateVerificationCode() string {
	rand.Seed(time.Now().UnixNano())
	code := rand.Intn(900000) + 100000 // 生成6位数字验证码
	return strconv.Itoa(code)
}

// IsValidEmail 验证邮箱格式
func IsValidEmail(email string) bool {
	// 简单的邮箱格式验证
	// 在实际应用中可能需要更复杂的验证
	return len(email) > 0 && len(email) <= 100 && 
		   len(email) > 5 && // 最短邮箱格式 a@b.c
		   email[0] != '@' && email[len(email)-1] != '@'
}