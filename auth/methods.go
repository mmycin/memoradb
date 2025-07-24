package auth

import (
	"encoding/json"
	"errors"

	"github.com/mmycin/memoradb/utils"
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

	// Write the encoded data to a file
	err = utils.WriteToFile(encodedData, fileName)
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
	encodedData, err := utils.ReadFromFile[string](fileName)
	if err != nil {
		return err
	}

	decodedData := utils.Decode(encodedData)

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

	encodedData = utils.Encode(string(jsonData))

	err = utils.WriteToFile(encodedData, fileName)
	if err != nil {
		return err
	}
	return nil
}

func ChangePassword(fileName string, oldPassword, newPassword string) error {
	encodedData, err := utils.ReadFromFile[string](fileName)
	if err != nil {
		return err
	}

	decodedData := utils.Decode(encodedData)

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

	encodedData = utils.Encode(string(jsonData))

	err = utils.WriteToFile(encodedData, fileName)
	if err != nil {
		return err
	}
	return nil
}

func ReadUser(fileName string) (User, error) {
	encodedData, err := utils.ReadFromFile[string](fileName)
	if err != nil {
		return User{}, err
	}

	decodedData := utils.Decode(encodedData)

	var user User
	err = json.Unmarshal([]byte(decodedData), &user)
	if err != nil {
		return User{}, err
	}

	return user, nil
}