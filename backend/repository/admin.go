package repository

import "studyhub/models"

func (r *Repository) ListUsers(page, limit int) ([]models.User, int, error) {
	var total int64
	if err := r.DB.Model(&models.User{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var users []models.User
	err := r.DB.Order("id ASC").
		Limit(limit).
		Offset((page - 1) * limit).
		Find(&users).Error
	if err != nil {
		return nil, 0, err
	}
	return users, int(total), nil
}

func (r *Repository) DeleteStudent(userID int64) error {
	res := r.DB.Where("id = ? AND role != 'admin'", userID).Delete(&models.User{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return models.ErrNotFound
	}
	return nil
}
