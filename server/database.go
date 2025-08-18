package main

type Contact struct {
	Id    string
	Name  string
	Phone string
	Email string
	Label string
}

var contacts []Contact = []Contact{}

func init() {
	logger.Infof("Initializing contacts database")
}

func AddContact(contact Contact) {
	contacts = append(contacts, contact)
}

func GetContacts() []Contact {
	return contacts
}

func DeleteContact(id string) {
	for i, contact := range contacts {
		if contact.Id == id {
			contacts = append(contacts[:i], contacts[i+1:]...)
			break
		}
	}
}
