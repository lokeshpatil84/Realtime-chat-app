@echo off
cd backend\connect && set GOOS=linux&& set GOARCH=amd64&& go build -o bootstrap main.go && powershell Compress-Archive -Path bootstrap -DestinationPath ..\connect.zip -Force && del bootstrap
cd ..\disconnect && set GOOS=linux&& set GOARCH=amd64&& go build -o bootstrap main.go && powershell Compress-Archive -Path bootstrap -DestinationPath ..\disconnect.zip -Force && del bootstrap
cd ..\message && set GOOS=linux&& set GOARCH=amd64&& go build -o bootstrap main.go && powershell Compress-Archive -Path bootstrap -DestinationPath ..\message.zip -Force && del bootstrap
cd ..\auth && set GOOS=linux&& set GOARCH=amd64&& go build -o bootstrap main.go && powershell Compress-Archive -Path bootstrap -DestinationPath ..\auth.zip -Force && del bootstrap
cd ..\..\terraform && terraform init && terraform apply -auto-approve