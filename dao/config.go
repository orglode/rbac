package dao

import (
	"context"

	"rbac/model"
)

func (d *Rabc) GetSystemConfigList(ctx context.Context, query model.SystemConfigQuery) ([]*model.SystemConfig, int64, error) {
	db := d.db.Slave(ctx).Table(model.SystemConfigTable)
	if query.ConfigKey != "" {
		db = db.Where("config_key LIKE ?", "%"+query.ConfigKey+"%")
	}
	if query.Remark != "" {
		db = db.Where("remark LIKE ?", "%"+query.Remark+"%")
	}
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	page := Paging{Page: query.Page, Size: query.Size}
	page.Normalize()
	list := make([]*model.SystemConfig, 0)
	err := db.Order("id DESC").Offset(page.Offset()).Limit(page.Size).Find(&list).Error
	return list, total, err
}

func (d *Rabc) GetSystemConfigById(ctx context.Context, id int64) (*model.SystemConfig, error) {
	data := &model.SystemConfig{}
	err := d.db.Slave(ctx).Table(model.SystemConfigTable).Where("id = ?", id).First(data).Error
	if err != nil {
		return nil, err
	}
	return data, nil
}

func (d *Rabc) GetSystemConfigByKey(ctx context.Context, key string) (*model.SystemConfig, error) {
	data := &model.SystemConfig{}
	err := d.db.Slave(ctx).Table(model.SystemConfigTable).Where("config_key = ?", key).First(data).Error
	if err != nil {
		return nil, err
	}
	return data, nil
}

func (d *Rabc) ExistSystemConfigKey(ctx context.Context, key string, excludeId int64) (bool, error) {
	db := d.db.Slave(ctx).Table(model.SystemConfigTable).Where("config_key = ?", key)
	if excludeId > 0 {
		db = db.Where("id <> ?", excludeId)
	}
	var cnt int64
	if err := db.Count(&cnt).Error; err != nil {
		return false, err
	}
	return cnt > 0, nil
}

func (d *Rabc) CreateSystemConfig(ctx context.Context, cfg *model.SystemConfig) error {
	return d.db.Master(ctx).Table(model.SystemConfigTable).Create(cfg).Error
}

func (d *Rabc) UpdateSystemConfig(ctx context.Context, cfg *model.SystemConfig) error {
	return d.db.Master(ctx).Table(model.SystemConfigTable).Where("id = ?", cfg.Id).
		Select("config_value", "remark", "updater_id", "updater_name", "updater_account", "update_time").
		Updates(cfg).Error
}

func (d *Rabc) DeleteSystemConfig(ctx context.Context, id int64) error {
	return d.db.Master(ctx).Table(model.SystemConfigTable).Where("id = ?", id).Delete(&model.SystemConfig{}).Error
}
