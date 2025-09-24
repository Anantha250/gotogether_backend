package database

import (
	"Softdev_Backend/models"
	"errors"
	"fmt"

	"gorm.io/gorm"
)

func SeedLocations(db *gorm.DB) {
	predefinedLocations := []models.Location{
		{Name: "KLLC", Lat: 13.72759188343765, Lng: 100.77846594420606},
		{Name: "หอประชุมใหญ่", Lat: 13.726621981584334, Lng: 100.77924163955377},
		{Name: "หอประชุมวิดะ", Lat: 13.727527529014107, Lng: 100.77742786286042},
		{Name: "ถาปัตย์", Lat: 13.72539419214379, Lng: 100.7774625002808},
		{Name: "FBT", Lat: 13.723304259163996, Lng: 100.78082921465816},
		{Name: "สถานีรถไฟหัวตะเข้", Lat: 13.728609202134422, Lng: 100.78299045879255},
		{Name: "หน้าคณะเกษตร(ตรงFBT)", Lat: 13.72491257356049, Lng: 100.7798852839208},
		{Name: "ซอยบ้านกลางสวน", Lat: 13.727667616772234, Lng: 100.7633823355789},
		{Name: "rnp", Lat: 13.727795122542135, Lng: 100.76448235045895},
		{Name: "ซอยหอใหม่", Lat: 13.727815675943107, Lng: 100.76519708580207},
		{Name: "AJ Park", Lat: 13.727844087679557, Lng: 100.76680313577057},
		{Name: "วัดปลูกศรัทธา", Lat: 13.725129990549075, Lng: 100.76848642022108},
		{Name: "เกกี4", Lat: 13.727877333768756, Lng: 100.76952455145418},
		{Name: "เกกี2", Lat: 13.727880523148867, Lng: 100.7703141532168},
		{Name: "Tops", Lat: 13.727795191582246, Lng: 100.77137353047702},
		{Name: "ตึก12ชั้น วิศวะ", Lat: 13.727458377941582, Lng: 100.77242727869235},
		{Name: "รถไฟพระจอม", Lat: 13.728164409338891, Lng: 100.77544812828474},
		{Name: "หอพัก", Lat: 13.72922708572541, Lng: 100.77470677777993},
		{Name: "ECC", Lat: 13.729227243619885, Lng: 100.7755718545573},
		{Name: "ยิมใหม่", Lat: 13.730191532438736, Lng: 100.77550997876791},
		{Name: "คณะแพทย์", Lat: 13.731077614239313, Lng: 100.77552142703696},
		{Name: "สาธิต", Lat: 13.731073632310663, Lng: 100.77629503855154},
		{Name: "อธิการ", Lat: 13.731029680624232, Lng: 100.77766712848262},
		{Name: "vidya", Lat: 13.730248609041858, Lng: 100.77998037578503},
		{Name: "ครุ", Lat: 13.72966184432201, Lng: 100.78093467219293},
		{Name: "บริหาร", Lat: 13.729833188671355, Lng: 100.78196928492515},
		{Name: "คณะทันตะ", Lat: 13.73125003072135, Lng: 100.78026326159204},
		{Name: "IT", Lat: 13.731143544365661, Lng: 100.78214346909574},
		{Name: "Kosen", Lat: 13.731435840376982, Lng: 100.7830738054404},
		{Name: "โรงบาล", Lat: 13.732034796474286, Lng: 100.78895977213335},
		{Name: "การบิน", Lat: 13.7302644277872, Lng: 100.78772470640419},
	}

	for _, loc := range predefinedLocations {
		var existingLoc models.Location
		if err := db.Where("name = ?", loc.Name).First(&existingLoc).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				if createErr := db.Create(&loc).Error; createErr != nil {
					fmt.Printf("Failed to seed location %s: %v\n", loc.Name, createErr)
				} else {
					fmt.Printf("Location %s seeded successfully.\n", loc.Name)
				}
			} else {
				fmt.Printf("Database error checking location %s: %v\n", loc.Name, err)
			}
		} else {
			// ถ้ามีอยู่แล้ว
			fmt.Printf("Location %s already exists (ID: %d).\n", loc.Name, existingLoc.ID)
		}
	}
	fmt.Println("Location seeding process completed.")
}