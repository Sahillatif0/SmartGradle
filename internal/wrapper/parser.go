package wrapper

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

const wrapperPropertiesFile = "gradle/wrapper/gradle-wrapper.properties"

type WrapperProperties struct {
	DistributionUrl string
	Version          string
}

func ParseWrapperProperties(path string) (*WrapperProperties, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open %s: %w", path, err)
	}
	defer file.Close()

	wp := &WrapperProperties{}
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		if strings.HasPrefix(line, "distributionUrl=") {
			wp.DistributionUrl = strings.TrimPrefix(line, "distributionUrl=")
			wp.Version = extractVersion(wp.DistributionUrl)
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("failed to read %s: %w", path, err)
	}

	if wp.DistributionUrl == "" {
		return nil, fmt.Errorf("distributionUrl not found in %s", path)
	}

	return wp, nil
}

func extractVersion(url string) string {
	url = strings.TrimPrefix(url, "distributionUrl=")
	url = strings.TrimPrefix(url, "\\=")
	url = strings.Trim(url, "\"'")

	parts := strings.Split(url, "/")
	for i := len(parts) - 1; i >= 0; i-- {
		part := parts[i]
		if strings.HasPrefix(part, "gradle-") && strings.HasSuffix(part, ".zip") {
			version := strings.TrimPrefix(part, "gradle-")
			version = strings.TrimSuffix(version, "-bin.zip")
			return version
		}
	}

	return ""
}

func FindWrapperProperties(projectPath string) (string, error) {
	paths := []string{
		projectPath + "/" + wrapperPropertiesFile,
		projectPath + "\\" + wrapperPropertiesFile,
	}

	for _, path := range paths {
		if _, err := os.Stat(path); err == nil {
			return path, nil
		}
	}

	return "", fmt.Errorf("gradle-wrapper.properties not found in %s", projectPath)
}
