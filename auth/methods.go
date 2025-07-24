package auth

import (
	"encoding/json"

	algorithm "github.com/mmycin/memoradb/algorithms"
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

	jsonData, err := json.Marshal(user)
	if err != nil {
		return err
	}

	encodedData := algorithm.Encode(string(jsonData))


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

	if actualUser.Username == user.Username && actualUser.Password == user.Password {
		return true, nil
	}

	return false, nil
}

func ChangeUserName(fileName string, newUserName string) error {
	// Read the encoded data from the file
	encodedData, err := utils.ReadFromFile[string](fileName)
	if err != nil {
		return err
	}

	// Decode the data
	decodedData := algorithm.Decode(encodedData)

	// Unmarshal the decoded data into a User struct
	var user User
	err = json.Unmarshal([]byte(decodedData), &user)
	if err != nil {
		return err
	}

	// Update the username
	user.Username = newUserName

	// Marshal the updated User struct back into JSON
	jsonData, err := json.Marshal(user)
	if err != nil {
		return err
	}

	// Encode the JSON data
	encodedData = algorithm.Encode(string(jsonData))

	// Write the encoded data to the file
	err = utils.WriteToFile(encodedData, fileName)
	if err != nil {
		return err
	}
	return nil
}

func ChangePassword(fileName string, newPassword string) error {
	// Read the encoded data from the file
	encodedData, err := utils.ReadFromFile[string](fileName)
	if err != nil {
		return err
	}

	// Decode the data
	decodedData := algorithm.Decode(encodedData)

	// Unmarshal the decoded data into a User struct
	var user User
	err = json.Unmarshal([]byte(decodedData), &user)
	if err != nil {
		return err
	}

	// Update the password
	user.Password = newPassword

	// Marshal the updated User struct back into JSON
	jsonData, err := json.Marshal(user)
	if err != nil {
		return err
	}

	// Encode the JSON data
	encodedData = algorithm.Encode(string(jsonData))

	// Write the encoded data to the file
	err = utils.WriteToFile(encodedData, fileName)
	if err != nil {
		return err
	}
	return nil
}

func ReadUser(fileName string) (User, error) {
	// Read the encoded data from the file
	encodedData, err := utils.ReadFromFile[string](fileName)
	if err != nil {
		return User{}, err
	}

	// Decode the data
	decodedData := algorithm.Decode(encodedData)

	// Unmarshal the decoded data into a User struct
	var user User
	err = json.Unmarshal([]byte(decodedData), &user)
	if err != nil {
		return User{}, err
	}

	return user, nil
}