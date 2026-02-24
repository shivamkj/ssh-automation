package shell

import (
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type Utils interface {
	AptInstall(packages []string) error
	SudoWriteFile(content, filePath string) error
	Download(path, url, fileHash string) error
	FilePerm(file, user, perm string) error
}

func (s *SSHClient) AptInstall(packages []string) error {
	_, err := s.Run("sudo apt-get install --no-install-recommends -y " + strings.Join(packages, " "))
	return err
}

func (s *SSHClient) Download(path, url, fileHash string) error {
	if _, err := s.Run("curl --retry 3 --retry-all-errors --retry-delay 5 -sSfLo " + path + " " + url); err != nil {
		return err
	}
	if _, err := s.Run(`echo "` + fileHash + ` ` + path + `" | sha512sum -c`); err != nil {
		return err
	}
	return nil
}

func (s *SSHClient) FilePerm(file, user, perm string) error {
	if _, err := s.Run("sudo chown " + user + ":" + user + " " + file); err != nil {
		return err
	}
	if _, err := s.Run("sudo chmod " + perm + " " + file); err != nil {
		return err
	}
	return nil
}

func (s *SSHClient) SudoWriteFile(content, filePath string) error {
	tempPath := "/tmp/temp_" + filepath.Base(filePath) + "_" + strconv.FormatInt(time.Now().UnixNano(), 10)
	if _, err := s.Run("cat > " + tempPath + " << 'EOF'\n" + content + "\nEOF"); err != nil {
		return err
	}
	if _, err := s.Run("sudo mv " + tempPath + " " + filePath); err != nil {
		return err
	}
	return nil
}
