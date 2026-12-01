# 🚀 PAYA VPN PANEL

### Your VPN Server. Your Rules. Your Control.

\<p align="center">   \<strong>A Modern, Lightweight & Custom VPN Management Panel\</strong> \</p>

\<p align="center">   \<img src="[https://img.shields.io/badge/PAYA-VPN%20PANEL-7c5cff?style=for-the-badge&logo=github](https://img.shields.io/badge/PAYA-VPN%20PANEL-7c5cff?style=for-the-badge\&logo=github)" />   \<img src="[https://img.shields.io/badge/ENGINE-sing--box-00c7b7?style=for-the-badge](https://img.shields.io/badge/ENGINE-sing--box-00c7b7?style=for-the-badge)" />   \<img src="[https://img.shields.io/badge/BACKEND-Go-00ADD8?style=for-the-badge&logo=go](https://img.shields.io/badge/BACKEND-Go-00ADD8?style=for-the-badge\&logo=go)" />   \<img src="[https://img.shields.io/badge/INTERFACE-HTML5-orange?style=for-the-badge&logo=html5](https://img.shields.io/badge/INTERFACE-HTML5-orange?style=for-the-badge\&logo=html5)" /> \</p>

---

## 🌌 About PAYA VPN PANEL

**PAYA VPN PANEL** is an independent VPN management project designed to make server administration easier, faster, and more accessible.

Built with **Go, HTML, CSS, JavaScript, and sing-box**, PAYA provides a modern web dashboard for managing VPN connections directly from your own VPS.

No 3X-UI. No unnecessary complexity. Just PAYA.

## ✨ Features

- 🎨 Modern Dark Dashboard
- ⚡ Lightweight Go Backend
- 🔐 Secure Administrator Authentication
- 👥 VPN User Management
- 🌐 Custom Dashboard Port
- 📂 Custom Dashboard URL Path
- 🔑 Automatic UUID & Password Generation
- 🔄 Automatic sing-box Configuration
- 🖥️ Server-side Service Management
- 🛡️ TLS Certificate Support
- 📊 Basic Server Status Monitoring

## 🌍 Supported Protocols

| Protocol         | Support    |
| ---------------- | ---------- |
| VLESS + TLS      | ✅          |
| VMess + TLS      | ✅          |
| Trojan + TLS     | ✅          |
| Shadowsocks      | ✅          |
| Hysteria2        | ✅          |
| TUIC             | ✅          |
| AnyTLS           | ✅          |
| SOCKS5           | ✅          |
| HTTP Proxy       | ✅          |
| WireGuard Server | 🚧 Planned |
| OpenVPN Server   | 🚧 Planned |

*Protocol support depends on sing-box compatibility, configuration, and client implementation.*

## 🧰 Technology Stack

| Technology | Purpose                      |
| ---------- | ---------------------------- |
| Go         | Backend                      |
| HTML5      | Dashboard                    |
| CSS3       | Interface Design             |
| JavaScript | Dashboard Interaction        |
| sing-box   | VPN Engine                   |
| JSON       | Configuration & User Storage |
| Linux      | Server Environment           |

## 📋 Requirements

- Ubuntu 22.04 / 24.04 / 26.04 or Debian
- Root access
- Internet connection
- Public VPS
- A domain and valid SSL certificate for TLS-based connections
- An available dashboard port

## ⚡ Quick Installation

Clone the repository:

```bash
git clone https://github.com/YOUR_USERNAME/PAYA_VPN_PANEL.git
```

Enter the project directory:

```bash
cd PAYA_VPN_PANEL
```

Start the installer:

```bash
sudo bash install.sh
```

Follow the installation questions and configure your dashboard.

## ⚙️ Installation Options

During installation, PAYA asks for:

1. Dashboard Port
2. Dashboard URL Path
3. Public Server IP or Domain
4. SSL Certificate Path
5. SSL Private Key Path
6. Administrator Username
7. Administrator Password

## 🔗 Dashboard Access

After installation:

```text
http://YOUR_SERVER_IP:8088/paya/
```

For production deployments, configure HTTPS and restrict public access to the administrator dashboard.

## 🖥️ Service Management

Check PAYA status:

```bash
systemctl status paya-vpn
```

Check sing-box:

```bash
systemctl status sing-box
```

View PAYA logs:

```bash
journalctl -u paya-vpn -f
```

Restart PAYA:

```bash
systemctl restart paya-vpn
```

## 📁 Project Structure

```text
PAYA_VPN_PANEL/
│
├── main.go
├── install.sh
├── README.md
├── paya.env.example
│
└── web/
    └── index.html
```

## 🔒 Security Notice

Security is a priority.

- Use a strong administrator password.
- Enable HTTPS for dashboard access.
- Do not expose administrative services unnecessarily.
- Keep your VPS and sing-box updated.
- Protect your configuration and private keys.
- Use only on servers and networks you are authorized to administer.

**Important:** This project is an initial release. Review and harden the installation before using it in production.

## 🛠️ Roadmap

- [x] Custom Go Backend
- [x] HTML Dashboard
- [x] sing-box Integration
- [x] Basic User Management
- [x] Custom Port & Path
- [x] Automatic Configuration Validation
- [ ] QR Code Generator
- [ ] Subscription Link Generator
- [ ] Traffic Usage Statistics
- [ ] Data Limits & Expiration Dates
- [ ] User Enable / Disable
- [ ] Backup & Restore
- [ ] Multi-Server Management
- [ ] Advanced SSL Management
- [ ] WireGuard Server Integration
- [ ] OpenVPN Server Integration

## 👨‍💻 Developer

**PAYA Development Team**

Designed with passion. Built for freedom. Powered by PAYA.

## 📜 License

This project is distributed under the MIT License. See the `LICENSE` file for details.

## ⭐ Support the Project

If you like PAYA VPN PANEL:

- ⭐ Star this repository.
- 🍴 Fork the project.
- 🐛 Report bugs.
- 💡 Suggest new features.
- 🤝 Contribute to development.

---

\<p align="center">
&#x20; \<strong>🔥 PAYA VPN PANEL\</strong>
&#x20; \<br/>
&#x20; \<em>One Server. Multiple Protocols. Total Control.\</em>
&#x20; \<br/>\<br/>
&#x20; © PAYA Development Team
&#x20; \<br/>
&#x20; \<strong>PAYA MADE THIS.\</strong>
\</p>
