//revive:disable:line-length-limit
package modules

import (
	"shell"
)

const (
	version           = "28.4.0"
	dockerBinURL      = "https://download.docker.com/linux/static/stable/x86_64/docker-" + version + ".tgz"
	dockerBinHash     = "dc5aa416e2e65ce9df76a25dc52dfce7fc872e1ebd53623c24bc23c0a9e6287f33fbfe19c518b605af240b3dbd74aaf4a14d7874612966dfb5df3bad02dd2e6e"
	rootlessBinURL    = "https://download.docker.com/linux/static/stable/x86_64/docker-rootless-extras-" + version + ".tgz"
	rootlessBinHash   = "71da76d1299b67fc678c3e6da9c2fa66d002d74618712444f3e7fda208814b95352d225bf0f78e6de90c3dee2ff485788b7cb7013492dacd3f9a3ed75a4fd785"
	slirp4netnsBinUrl = "https://github.com/rootless-containers/slirp4netns/releases/download/v1.3.3/slirp4netns-x86_64"
	slirp4netnsHash   = "4adda61fc0e61a11229e950557e2ac21cfbf1d5271b6ad6e37f2456903ef97eaa2cd51f7fa9341f7db461c71080fd8a37b476eb39ffd3d61f8f17d0c2edfc436"
	dockerUser        = "rootless"
	dockerSudo        = "sudo -u " + dockerUser + " "
	xdgDir            = "/home/" + dockerUser + "/.docker/xdg"
	DockerHost        = "unix://" + xdgDir + "/docker.sock"
)

// settings override for docker
const serviceConfig = `
[Service]
Environment="DOCKERD_ROOTLESS_ROOTLESSKIT_FLAGS=--ipv6"
Environment="DOCKERD_ROOTLESS_ROOTLESSKIT_NET=slirp4netns"
Environment="DOCKERD_ROOTLESS_ROOTLESSKIT_PORT_DRIVER=builtin"
`

func DockerInstall(s shell.Exec) error {
	// Create User for Docker
	s.RunP("sudo useradd --shell /bin/bash --create-home " + dockerUser + " || true")

	// Download Binaries
	const tmpDir = "/tmp/docker-install"
	s.RunP("mkdir -p " + tmpDir)
	const binTemp = tmpDir + "/docker.tgz"
	s.Download(binTemp, dockerBinURL, dockerBinHash)
	const rootlessBinTemp = tmpDir + "/rootless.tgz"
	s.Download(rootlessBinTemp, rootlessBinURL, rootlessBinHash)

	// Extract Binaries
	const bin = "/usr/local/bin"
	s.RunP("sudo tar xzf " + binTemp + " --strip-components=1 -C " + bin)
	s.RunP("sudo tar xzf " + rootlessBinTemp + " --strip-components=1 -C " + bin)
	// rootless kit should be in /usr/bin, otherwise would require configuring apparmor rule
	s.RunP("sudo mv " + bin + "/rootlesskit /usr/bin/rootlesskit")

	// Download slirp4netns (network driver)
	const tempSlirp4netns = tmpDir + "/slirp4netns"
	s.Download(tempSlirp4netns, slirp4netnsBinUrl, slirp4netnsHash)
	s.RunP("sudo mv " + tempSlirp4netns + " " + bin + "/slirp4netns")

	// Update Binary owner and permission
	const perm = "u+g=rx,o="
	s.FilePerm(bin+"/docker*", dockerUser, perm)
	s.FilePerm(bin+"/containerd*", dockerUser, perm)
	s.FilePerm(bin+"/runc", dockerUser, perm)
	s.FilePerm(bin+"/slirp4netns", dockerUser, perm)

	// Update install script, to set correct XDG_RUNTIME_DIR & DOCKER_HOST env var
	setupBin := bin + "/dockerd-rootless-setuptool.sh"
	s.RunP(`sudo sed -i 's|DOCKER_HOST="unix://\$XDG_RUNTIME_DIR/docker.sock" ||' ` + setupBin)
	s.RunP(`sudo sed -i 's|\[Service\]|\[Service\]\n\t\t\tEnvironment=XDG_RUNTIME_DIR=` + xdgDir + `| ' ` + setupBin)

	// Setup Rootless container
	s.AptInstall([]string{"uidmap"})
	s.RunP("sudo modprobe nf_tables")
	s.RunP(dockerSudo + "mkdir -p " + xdgDir)
	s.RunP("sudo loginctl enable-linger " + dockerUser)
	s.RunP("sudo systemctl start user@$(id -u " + dockerUser + ").service")
	// Discard Stdout (very length unnecessary info)
	if err := runDockerUserShell(s, "dockerd-rootless-setuptool.sh install > /dev/null"); err != nil {
		return err
	}

	// Add settings override for docker
	const serviceDir = "/home/" + dockerUser + "/.config/systemd/user/docker.service.d"
	s.RunP(dockerSudo + "mkdir -p " + serviceDir)
	const confFile = serviceDir + "/override.conf"
	if err := s.SudoWriteFile(serviceConfig, confFile); err != nil {
		return err
	}
	if err := s.FilePerm(confFile, dockerUser, "u+g=r,o="); err != nil {
		return err
	}

	// To allow exposing privileged ports (< 1024) like common port 80, 443 etc.
	s.RunP("sudo setcap cap_net_bind_service=ep $(which rootlesskit)")

	// Restart for above changes to take place
	if err := runDockerUserShell(s, `
systemctl --user daemon-reload
systemctl --user restart docker.service
`); err != nil {
		return err
	}

	// Cleanup
	s.RunP("sudo rm -rf " + tmpDir)
	s.RunP("sudo rm -f " + bin + "/ctr")
	s.RunP("sudo rm -f " + setupBin)
	s.RunP("sudo rm -f " + bin + "/vpnkit")
	return nil
}

func runDockerUserShell(s shell.Exec, command string) error {
	_, err := s.Run(`sudo -u ` + dockerUser + ` bash << 'EOF'
export XDG_RUNTIME_DIR="/run/user/$(id -u)"
export DOCKER_HOST="` + DockerHost + `"
` + command + `
EOF
`)
	return err
}
