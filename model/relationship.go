package model

import "gorm.io/gorm"

const Relation_Table = "relationships"

type Relationship struct {
	gorm.Model
	Doctor  uint `json:"doctor"`
	Patient uint `json:"patient"`
}

type TherapeuticRelationship struct {
	Doctor   uint   `json:"doctor"`
	Patients []uint `json:"patients"`
}

func (t *TherapeuticRelationship) Get(db *gorm.DB) error {
	doctor := t.Doctor
	var relationships []Relationship
	err := db.Table(Relation_Table).Where(Eq("doctor", doctor)).Find(&relationships).Error
	if err != nil {
		return err
	}
	for _, relation := range relationships {
		t.Patients = append(t.Patients, relation.Patient)
	}
	return nil
}

func (t *TherapeuticRelationship) Add(db *gorm.DB) error {
	doctor := t.Doctor
	for _, patient := range t.Patients {
		relationship := &Relationship{
			Doctor:  doctor,
			Patient: patient,
		}
		err := db.Create(relationship).Error
		if err != nil {
			return err
		}
	}
	return nil
}

func (r *Relationship) Delete(db *gorm.DB) error {
	return db.Delete(r).Error
}
