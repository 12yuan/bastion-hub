package ssh

import (
	"bytes"
	"fmt"
	"time"

	"github.com/12yuan/bastion-hub/backend/internal/model"
	"golang.org/x/crypto/ssh"
	"gorm.io/gorm"
)

// Connect 建立 SSH 连接
func Connect(host *model.Host, timeout time.Duration) (*ssh.Client, error) {
	config := &ssh.ClientConfig{
		User:            host.User,
		HostKeyCallback: ssh.InsecureIgnoreHostKey(), // 生产环境应使用已知主机密钥
		Timeout:         timeout,
	}

	// 根据认证类型设置认证方式
	switch host.AuthType {
	case "password":
		config.Auth = []ssh.AuthMethod{
			ssh.Password(host.Password),
		}
	case "key":
		// 解析私钥
		var signer ssh.Signer
		var err error

		if host.Passphrase != "" {
			signer, err = ssh.ParsePrivateKeyWithPassphrase([]byte(host.PrivateKey), []byte(host.Passphrase))
		} else {
			signer, err = ssh.ParsePrivateKey([]byte(host.PrivateKey))
		}

		if err != nil {
			return nil, fmt.Errorf("解析私钥失败: %w", err)
		}

		config.Auth = []ssh.AuthMethod{
			ssh.PublicKeys(signer),
		}
	default:
		return nil, fmt.Errorf("不支持的认证类型: %s", host.AuthType)
	}

	// 连接服务器
	address := fmt.Sprintf("%s:%d", host.Host, host.Port)
	client, err := ssh.Dial("tcp", address, config)
	if err != nil {
		return nil, fmt.Errorf("连接 SSH 服务器失败: %w", err)
	}

	return client, nil
}

// HandleSSHSession 处理 SSH 会话
func HandleSSHSession(client *ssh.Client, wsConn interface{}, session *model.Session, db *gorm.DB) {
	// 创建会话
	sshSession, err := client.NewSession()
	if err != nil {
		session.Status = "error"
		session.EndTime = time.Now()
		db.Save(session)
		return
	}
	defer sshSession.Close()

	// 设置终端模式
	modes := ssh.TerminalModes{
		ssh.ECHO:          1,
		ssh.TTY_OP_ISPEED: 14400,
		ssh.TTY_OP_OSPEED: 14400,
	}

	// 请求伪终端
	if err := sshSession.RequestPty("xterm", 40, 120, modes); err != nil {
		session.Status = "error"
		session.EndTime = time.Now()
		db.Save(session)
		return
	}

	// 获取输入输出
	stdin, _ := sshSession.StdinPipe()
	stdout, _ := sshSession.StdoutPipe()
	stderr, _ := sshSession.StderrPipe()

	// 启动 shell
	if err := sshSession.Shell(); err != nil {
		session.Status = "error"
		session.EndTime = time.Now()
		db.Save(session)
		return
	}

	// TODO: 实现 WebSocket 与 SSH 之间的双向数据转发
	// 这里需要根据具体的 WebSocket 库实现

	// 合并标准输出和标准错误
	output := &bytes.Buffer{}
	go func() {
		buf := make([]byte, 1024)
		for {
			n, err := stdout.Read(buf)
			if err != nil {
				break
			}
			output.Write(buf[:n])
			// 发送到 WebSocket
		}
	}()

	go func() {
		buf := make([]byte, 1024)
		for {
			n, err := stderr.Read(buf)
			if err != nil {
				break
			}
			output.Write(buf[:n])
			// 发送到 WebSocket
		}
	}()

	// 等待会话结束
	sshSession.Wait()

	// 更新会话状态
	session.Status = "closed"
	session.EndTime = time.Now()
	db.Save(session)

	_ = stdin
	_ = output
}
