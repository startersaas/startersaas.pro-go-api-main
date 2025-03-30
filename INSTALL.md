go mod tidy
go mod vendor
go mod verify
go run main.go
go install github.com/cosmtrek/air@latest
air init
air

cd /var/www/startersaas.pro/backend/libs_go  # Navigate to project directory
go build -o api-server  # Build the binary
sudo nano /etc/systemd/system/goapi.service
[Unit]
Description=Go API Server
After=network.target

[Service]
Type=simple
User=root
WorkingDirectory=/var/www/startersaas.pro/backend/libs_go
ExecStart=/var/www/startersaas.pro/backend/libs_go/api-server
Restart=on-failure

[Install]
WantedBy=multi-user.target
sudo systemctl daemon-reload
sudo systemctl start goapi
sudo systemctl enable goapi
sudo systemctl status goapi
sudo journalctl -u goapi -f
sudo systemctl stop goapi  # Stop the service
sudo systemctl restart goapi  # Restart the service

npm install -g pm2
pm2 start ./api-server --name goapi
pm2 save
pm2 startup
pm2 list
pm2 logs goapi
pm2 restart goapi