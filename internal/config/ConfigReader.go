package config

import (
	"anilody/internal/model"
	"anilody/internal/helper"
	"bufio"
	"fmt"
	"os"
	"strings"
)

func ReadUserConfig(sPath string) model.UserConfig {
	sFile, err := os.Open(sPath)
	if err != nil {
		panic(fmt.Sprintf("Error Opening %s\n%v", sPath, err))
	}
	defer func(sFile *os.File) {
		err := sFile.Close()
		if err != nil {
			panic(fmt.Sprintf("Error Closing %s\n%v", sPath, err))
		}
	}(sFile)

	var userConfig model.UserConfig
	fileScanner := bufio.NewScanner(sFile)
	for fileScanner.Scan() {
		currLine := fileScanner.Text()
		if currLine == "" || currLine[0] == '#' {
			continue
		}

		keyValue := strings.SplitN(currLine, "=", 2)
		if len(keyValue) != 2 {
			panic(fmt.Sprintf("Error Reading %s", sPath))
		}

		key := keyValue[0]
		value := keyValue[1]
		updateUserConfig(key, value, &userConfig)
	}

	return userConfig
}

func updateUserConfig(key string, value string, userConfig *model.UserConfig) {
	switch key {
	case "userName":
		userConfig.UserName = value
	case "userSite":
		userConfig.UserSite = value

	case "outPath":
		userConfig.OutPath = value
	case "threadsCount":
		userConfig.ThreadsCount = helper.ParseInt(value)

	case "musicNameFormat":
		userConfig.MusicNameFormat = value
	case "capWords":
		userConfig.CapWords = value != "0"
	case "lowWords":
		userConfig.LowWords = value != "0"
	case "fmtNums":
		userConfig.FmtNums = value != "0"

	case "applyImage":
		userConfig.ApplyImage = value != "0"
	case "upScaleImageWidth":
		userConfig.UpScaleImageWidth = value

	case "incOp":
		userConfig.IncOp = value != "0"
	case "incEd":
		userConfig.IncEd = value != "0"

	case "minScore":
		userConfig.MinScore = helper.ParseFloat32(value)
	case "maxScore":
		userConfig.MaxScore = helper.ParseFloat32(value)
	case "statusList":
		userConfig.StatusList = strings.Split(value, "|")
		for i, status := range userConfig.StatusList {
			userConfig.StatusList[i] = strings.ToUpper(status)
		}
	}
}
