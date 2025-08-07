package auth

import (
	"encoding/json"
	"errors"

	"github.com/mmycin/memoradb/engine/utils"
)

func Register(user User, fileName string) error {
	if (user == User{}) {
		user = User{
			Username: "admin",
			Password: "admin",
		}
	}

	if err := user.Validate(); err != nil {
		return err
	}

	// Hash password before storing
	user.Password = utils.HashPassword(user.Password)

	jsonData, err := json.Marshal(user)
	if err != nil {
		return err
	}

	encodedData := utils.Encode(string(jsonData))
	encodedDataBuf, err := utils.WriteBuffer(encodedData)
	if err != nil {
		return err
	}

	// Write the encoded data to a file
	err = utils.WriteToFile(encodedDataBuf, fileName)
	if err != nil {
		return err
	}

	return nil
}

func Login(fileName string, user User) (bool, error) {
	err := user.Validate()
	if err != nil {
		return false, err
	}

	actualUser, err := ReadUser(fileName)
	if err != nil {
		return false, err
	}

	// Hash the password input for comparison
	inputHashedPwd := utils.HashPassword(user.Password)

	if actualUser.Username == user.Username && actualUser.Password == inputHashedPwd {
		return true, nil
	}

	return false, nil
}

func ChangeUserName(fileName string, newUserName string) error {
	encodedData, err := utils.ReadFromFile[[]byte](fileName)
	if err != nil {
		return err
	}
	encodedStr, err := utils.ReadBuffer(encodedData)
	if err != nil {
		return err
	}

	decodedData := utils.Decode(encodedStr)

	var user User
	err = json.Unmarshal([]byte(decodedData), &user)
	if err != nil {
		return err
	}

	user.Username = newUserName

	jsonData, err := json.Marshal(user)
	if err != nil {
		return err
	}

	encodedOutData := utils.Encode(string(jsonData))
	encodedOutDataBuf, err := utils.WriteBuffer(encodedOutData)
	if err != nil {
		return err
	}

	err = utils.WriteToFile(encodedOutDataBuf, fileName)
	if err != nil {
		return err
	}
	return nil
}

func ChangePassword(fileName string, oldPassword, newPassword string) error {
	encodedData, err := utils.ReadFromFile[[]byte](fileName)
	if err != nil {
		return err
	}

	encodedStr, err := utils.ReadBuffer(encodedData)
	if err != nil {
		return err
	}

	decodedData := utils.Decode(encodedStr)

	var user User
	err = json.Unmarshal([]byte(decodedData), &user)
	if err != nil {
		return err
	}

	// Verify old password by hashing and comparing
	if user.Password != utils.HashPassword(oldPassword) {
		return errors.New("old password does not match")
	}

	// Update password after hashing
	user.Password = utils.HashPassword(newPassword)

	jsonData, err := json.Marshal(user)
	if err != nil {
		return err
	}

	encodedOutData := utils.Encode(string(jsonData))
	encodedOutDataBuf, err := utils.WriteBuffer(encodedOutData)
	if err != nil {
		return err
	}

	err = utils.WriteToFile(encodedOutDataBuf, fileName)
	if err != nil {
		return err
	}
	return nil
}

func ReadUser(fileName string) (User, error) {
	encodedData, err := utils.ReadFromFile[[]byte](fileName)
	if err != nil {
		return User{}, err
	}

	encodedStr, err := utils.ReadBuffer(encodedData)
	if err != nil {
		return User{}, err
	}
	decodedData := utils.Decode(encodedStr)

	var user User
	err = json.Unmarshal([]byte(decodedData), &user)
	if err != nil {
		return User{}, err
	}

	return user, nil
}