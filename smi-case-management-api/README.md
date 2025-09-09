<div id="top"></div>

# SMI Case Management API

## 📄 Description

<p style="text-indent: 0.3in">An API for Case Management.</p>
<div align="right">
    <p>(<a href="#top">back to top</a>)</p>
</div>

## 🏠 Setup Local Environment

1. Install Go (1.22 or higher)
   - For this project, you are required to download version 1.22.
   - The Go installation page can be accessed here: [https://go.dev/doc/install](https://go.dev/doc/install)
   - For an example, here are a few notes for installing Go 1.22 on Ubuntu:

```bash
    # Get architecture (amd, arm, etc...)
    dpkg --print-architecture

    # Get archive file based on OS architecture
    wget -c https://go.dev/dl/go1.22.5.linux-amd64.tar.gz

    # Unzip to /usr/local
    tar -C /usr/local/ -xzf go1.22.5.linux-amd64.tar.gz

    # Export path
    export PATH=$PATH:/usr/local/go/bin # global
    export PATH=$PATH:$HOME/go/bin # local user
```

2. If Go is already installed, please verify the installation by running the version command (to check the version).

```bash
# this command below should produce output similar to:
# go version go1.22.5 darwin/arm64

go version
```

3. Install swag cli

```bash
# The "swag" CLI is used to generate Swagger documentation.

go install github.com/swaggo/swag/cmd/swag@latest
```

4. Install air (Go 1.22 or higher)

```bash
# "air" is used for live reloading of the Go application.
go install github.com/air-verse/air@latest
```

<div align="right">
    <p>(<a href="#top">back to top</a>)</p>
</div>

## 🏃️ Run Locally using Visual Studio Code (without Docker)

1. Clone the project

```bash
  git clone https://gitlab.syntechmi.com/naufal/smi-case-management-api
```

2. Go to the project directory

```bash
  # move to smi-case-management-api dir
  cd smi-case-management-api
  
  # initialize swagger documentation
  swag init
  
  # start app
  go run main.go
```

3. Now, you can access `http://localhost:8000` in web browser

<div align="right">
    <p>(<a href="#top">back to top</a>)</p>
</div>

## 🏃️ Run Locally using Docker

The Docker commands and other general commands have been simplified with a `Makefile`. Make sure your environment supports the `make` command. If you are using a Windows operating system, please see how to install it here: [Install make using chocolatey](#install-make-using-chocolatey). Commands in the makefile that you can run include:

```bash
  # initialize swagger docs & run app
  make dev

  # remove existing containers
  make deploy

  # run apps in (docker) container
  make deploy
```

<div align="right">
    <p>(<a href="#top">back to top</a>)</p>
</div>

## ✈️ Deployment

Below is an example of the deployment process using Docker on a Linux operating system:

```bash
# do ssh into server
ssh -l devops-naufal 172.16.200.50 # password = ubuntu

# login super user
sudo su # password = ubuntu

# move directory into app dir
cd ~/deployment/staging/smi-case-management-api-stage # for staging
cd ~/deployment/production/smi-case-management-api-prod # for production

# pull latest code
git pull

# remove current container(s), if exist
make remove

# run all services with docker
make deploy env=development # for development
make deploy env=staging # for staging
make deploy env=production # for production
```

<div align="right">
    <p>(<a href="#top">back to top</a>)</p>
</div>

## 🔓 Setup HTTPS for local domain (Docker)

Before running the commands below, make sure you are in the `docker/nginx/certs` directory.

```bash
#-------------------------------------------------
# 1. Generate self-signed SSL cert
#-------------------------------------------------

openssl genpkey -algorithm RSA -out smi-case-management-api.dev.key

#-------------------------------------------------
# 2. Create CSR with cnf file
#-------------------------------------------------

#------------------- with cnf
openssl req -new -key smi-case-management-api.dev.key -out smi-case-management-api.dev.csr -config smi-case-management-api.cnf

#------------------- without cnf file
openssl req -new -key smi-case-management-api.dev.key -out smi-case-management-api.dev.csr

#-------------------------------------------------
# 3. Create cert with cnf file
#-------------------------------------------------

#------------------- with cnf
openssl x509 -req -days 3650 -in smi-case-management-api.dev.csr -signkey smi-case-management-api.dev.key -out smi-case-management-api.dev.pem -extensions v3_req -extfile smi-case-management-api.cnf

#------------------- without cnf file
openssl x509 -req -days 3650 -in smi-case-management-api.dev.csr -signkey smi-case-management-api.dev.key -out smi-case-management-api.dev.pem

#-------------------------------------------------
# 4. Verify cert
#-------------------------------------------------

openssl x509 -in smi-case-management-api.dev.pem -text -noout

#-------------------------------------------------
# 5. Convert PEM to CRT
#-------------------------------------------------

#------------------- Windows
openssl x509 -outform der -in smi-case-management-api.dev.pem -out smi-case-management-api.dev.crt

#------------------- MacOS (doesn't need to be converted to CRT)

#-------------------------------------------------
# 6. Add cert to operating system
#-------------------------------------------------

#------------------- Windows
certutil -addstore "Root" "smi-case-management-api.dev.crt"

#------------------- MacOS
sudo security add-trusted-cert -d -r trustRoot -k /Library/Keychains/System.keychain smi-case-management-api.dev.pem

#-------------------------------------------------
# 7. (Optional) Delete cert from operating system
#-------------------------------------------------

#------------------- Windows
# Get serial number
certutil -store "Root"

# Example output:
CertUtil: -store command completed successfully.
Root "Trusted Root Certification Authorities"
=======================================
...
Serial Number: 123456789ABCDEF123456789ABCDEF12
Issuer: CN=smi-case-management-api.dev
NotBefore: 1/1/2023 12:00 PM
NotAfter: 12/31/2025 12:00 PM
Thumbprint(sha1): 11 30 d4 ac b7 e2 48 fc 96 e4 2f 38 b4 77 8b 34 44 26 b7 05
...

# Delete cert by serial number
# command: certutil -delstore "Root" "<SerialNumber>"
# change <SerialNumber> with cert serial number
# i.e.:
certutil -delstore "Root" "439eb660b571c9dfdf1b243a6b2fdbad2ba5c181"

#------------------- MacOS
# Get SHA1 hash
sudo security find-certificate -a -c "smi-case-management-api.dev" -Z /Library/Keychains/System.keychain

# Example output:
SHA-1 hash: 1130D4ACB7E248FC96E42F38B4778B344426B705
keychain: "/Library/Keychains/System.keychain"
...

# Delete cert by SHA1 hash
# command: sudo security delete-certificate -Z <SHA-1 hash> /Library/Keychains/System.keychain
# change <SHA-1 hash> with cert hash
# i.e:
sudo security delete-certificate -Z 8CBA5DC31F4C07069AAAA743390E2C169F5F5929 /Library/Keychains/System.keychain
```

<div align="right">
    <p>(<a href="#top">back to top</a>)</p>
</div>

<div id="install-make-using-chocolatey"></div>

## 🍫 [Windows] Install `make` using `chocolatey`

- For further details, the Chocolatey installation page can be accessed here: [https://chocolatey.org/install](https://chocolatey.org/install).
- In brief, I have summarized it in the notes below:

```powershell
#-------------------------------------------------
# With PowerShell, you must ensure Get-ExecutionPolicy is not Restricted.
# We suggest using Bypass to bypass the policy to get things installed 
# or AllSigned for quite a bit more security.

# Run Get-ExecutionPolicy. 
Get-ExecutionPolicy

# If it returns Restricted, then run Set-ExecutionPolicy AllSigned or Set-ExecutionPolicy Bypass -Scope Process.
Set-ExecutionPolicy AllSigned
# or
Set-ExecutionPolicy Bypass -Scope Process

# Run this command below to install chocolatey.
Set-ExecutionPolicy Bypass -Scope Process -Force; [System.Net.ServicePointManager]::SecurityProtocol = [System.Net.ServicePointManager]::SecurityProtocol -bor 3072; iex ((New-Object System.Net.WebClient).DownloadString('https://community.chocolatey.org/install.ps1'))

# If success, verify choco by using "choco --version".
choco --version

# (Optional) Export path if choco command not recognized.
export PATH=$PATH:/c/ProgramData/chocolatey/bin
```

<div align="right">
    <p>(<a href="#top">back to top</a>)</p>
</div>

## 📑 Tech Stack

* Go 1.22 ([https://go.dev/](https://go.dev/))
* Go Fiber ([https://gofiber.io/](https://gofiber.io/))
* SQL Server ([https://github.com/denisenkom/go-mssqldb](https://github.com/denisenkom/go-mssqldb))
* Docker ([https://www.docker.com/](https://www.docker.com/))

<div align="right">
    <p>(<a href="#top">back to top</a>)</p>
</div>

## 👥 Authors

- [syntechmi.com](https://www.syntechmi.com/)

<div align="right">
    <p>(<a href="#top">back to top</a>)</p>
</div>
