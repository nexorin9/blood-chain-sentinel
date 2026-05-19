package sensitive

import (
	"strings"

	"blood-chain-sentinel/internal/models"
)

// Masker 脱敏处理器
type Masker struct{}

// NewMasker 创建脱敏处理器
func NewMasker() *Masker {
	return &Masker{}
}

// MaskPatientID 患者ID脱敏：保留前3后4位
func (m *Masker) MaskPatientID(patientID string) string {
	if patientID == "" {
		return ""
	}
	if len(patientID) <= 7 {
		return patientID[:2] + strings.Repeat("*", len(patientID)-2)
	}
	return patientID[:3] + "***" + patientID[len(patientID)-4:]
}

// MaskNurseID 护士ID脱敏：保留科室代码+后3位
func (m *Masker) MaskNurseID(nurseID string) string {
	if nurseID == "" {
		return ""
	}
	if len(nurseID) <= 6 {
		return nurseID[:2] + strings.Repeat("*", len(nurseID)-2)
	}
	// 科室代码通常在前4位
	return nurseID[:4] + "**" + nurseID[len(nurseID)-3:]
}

// MaskBloodBagID 血袋编号不脱敏（条码需保留可读性）
func (m *Masker) MaskBloodBagID(bagID string) string {
	return bagID
}

// DesensitizeAlert 对告警对象执行全套脱敏
func (m *Masker) DesensitizeAlert(alert *models.ColdChainAlert) models.ColdChainAlert {
	// 血袋编号不脱敏
	return *alert
}

// DesensitizeConveyorCard 对传导卡执行全套脱敏
func (m *Masker) DesensitizeConveyorCard(card *models.ConveyorCard) *models.ConveyorCard {
	if card == nil {
		return nil
	}
	// 脱敏患者姓名
	if card.PatientName != "" && len(card.PatientName) > 1 {
		card.PatientName = card.PatientName[:1] + strings.Repeat("*", len(card.PatientName)-1)
	}
	// 血袋编号不脱敏
	return card
}