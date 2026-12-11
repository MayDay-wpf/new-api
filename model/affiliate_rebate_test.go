package model

import (
	"fmt"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/setting/operation_setting"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func withAffiliateRebateSetting(t *testing.T, enabled bool, percent float64, confirmed bool) {
	t.Helper()
	oldEnabled, oldPercent := common.AffiliateRebateEnabled, common.AffiliateRebatePercent
	paymentSetting := operation_setting.GetPaymentSetting()
	oldConfirmed, oldVersion := paymentSetting.ComplianceConfirmed, paymentSetting.ComplianceTermsVersion
	t.Cleanup(func() {
		common.AffiliateRebateEnabled = oldEnabled
		common.AffiliateRebatePercent = oldPercent
		paymentSetting.ComplianceConfirmed = oldConfirmed
		paymentSetting.ComplianceTermsVersion = oldVersion
	})
	common.AffiliateRebateEnabled = enabled
	common.AffiliateRebatePercent = percent
	paymentSetting.ComplianceConfirmed = confirmed
	paymentSetting.ComplianceTermsVersion = operation_setting.CurrentComplianceTermsVersion
}

func TestAffiliateRebateQuota(t *testing.T) {
	withAffiliateRebateSetting(t, true, 10, true)
	assert.Equal(t, 100, affiliateRebateQuota(1000))
	assert.Equal(t, 99, affiliateRebateQuota(999))
	assert.Equal(t, 0, affiliateRebateQuota(0))

	withAffiliateRebateSetting(t, true, 33.33, true)
	assert.Equal(t, 333, affiliateRebateQuota(1000))

	withAffiliateRebateSetting(t, true, 100, true)
	assert.Equal(t, 1000, affiliateRebateQuota(1000))

	withAffiliateRebateSetting(t, false, 10, true)
	assert.Equal(t, 0, affiliateRebateQuota(1000))

	withAffiliateRebateSetting(t, true, 10, false)
	assert.Equal(t, 0, affiliateRebateQuota(1000))
}

func createAffiliateTestUser(t *testing.T, username string, inviterId int, status int) *User {
	t.Helper()
	user := &User{
		Username:  username,
		AffCode:   username + "-aff",
		InviterId: inviterId,
		Status:    status,
	}
	require.NoError(t, DB.Create(user).Error)
	return user
}

func TestCreditAffiliateRebateTx(t *testing.T) {
	withAffiliateRebateSetting(t, true, 10, true)

	inviter := createAffiliateTestUser(t, fmt.Sprintf("inviter-%s", t.Name()), 0, common.UserStatusEnabled)
	invitee := createAffiliateTestUser(t, fmt.Sprintf("invitee-%s", t.Name()), inviter.Id, common.UserStatusEnabled)

	var (
		inviterId int
		rebate    int
	)
	err := DB.Transaction(func(tx *gorm.DB) error {
		var err error
		inviterId, rebate, err = creditAffiliateRebateTx(tx, invitee.Id, 1000)
		return err
	})
	require.NoError(t, err)
	assert.Equal(t, inviter.Id, inviterId)
	assert.Equal(t, 100, rebate)

	var reloaded User
	require.NoError(t, DB.First(&reloaded, inviter.Id).Error)
	assert.Equal(t, 100, reloaded.AffQuota)
	assert.Equal(t, 100, reloaded.AffHistoryQuota)

	var unchanged User
	require.NoError(t, DB.First(&unchanged, invitee.Id).Error)
	assert.Zero(t, unchanged.AffQuota)
	assert.Zero(t, unchanged.AffHistoryQuota)
}

func TestCreditAffiliateRebateSkipsSelfAndDisabledInviter(t *testing.T) {
	withAffiliateRebateSetting(t, true, 10, true)

	self := createAffiliateTestUser(t, fmt.Sprintf("self-%s", t.Name()), 0, common.UserStatusEnabled)
	require.NoError(t, DB.Model(&User{}).Where("id = ?", self.Id).Update("inviter_id", self.Id).Error)

	var selfInviterId, selfRebate int
	err := DB.Transaction(func(tx *gorm.DB) error {
		var err error
		selfInviterId, selfRebate, err = creditAffiliateRebateTx(tx, self.Id, 1000)
		return err
	})
	require.NoError(t, err)
	assert.Zero(t, selfInviterId)
	assert.Zero(t, selfRebate)

	disabledInviter := createAffiliateTestUser(t, fmt.Sprintf("disabled-inviter-%s", t.Name()), 0, common.UserStatusDisabled)
	invitee := createAffiliateTestUser(t, fmt.Sprintf("disabled-invitee-%s", t.Name()), disabledInviter.Id, common.UserStatusEnabled)

	var inviterId, rebate int
	err = DB.Transaction(func(tx *gorm.DB) error {
		var err error
		inviterId, rebate, err = creditAffiliateRebateTx(tx, invitee.Id, 1000)
		return err
	})
	require.NoError(t, err)
	assert.Zero(t, inviterId)
	assert.Zero(t, rebate)

	var reloaded User
	require.NoError(t, DB.First(&reloaded, disabledInviter.Id).Error)
	assert.Zero(t, reloaded.AffQuota)
	assert.Zero(t, reloaded.AffHistoryQuota)
}

func TestEpayTopUpCreditsAffiliateRebate(t *testing.T) {
	withAffiliateRebateSetting(t, true, 10, true)
	require.NoError(t, DB.AutoMigrate(&UserCoupon{}))

	inviter := createAffiliateTestUser(t, fmt.Sprintf("epay-inviter-%s", t.Name()), 0, common.UserStatusEnabled)
	invitee := createAffiliateTestUser(t, fmt.Sprintf("epay-invitee-%s", t.Name()), inviter.Id, common.UserStatusEnabled)

	creditedQuota, err := common.WalletQuotaFromDecimalStrict(
		decimal.NewFromInt(10).Mul(decimal.NewFromFloat(common.QuotaPerUnit)),
	)
	require.NoError(t, err)

	topUp := &TopUp{
		UserId:          invitee.Id,
		Amount:          10,
		Money:           10,
		TradeNo:         fmt.Sprintf("affiliate-rebate-%s", t.Name()),
		PaymentMethod:   "alipay",
		PaymentProvider: PaymentProviderEpay,
		CreateTime:      common.GetTimestamp(),
		Status:          common.TopUpStatusPending,
	}
	require.NoError(t, DB.Create(topUp).Error)

	alreadyDone, err := RechargeEpay(topUp.TradeNo, "", "127.0.0.1")
	require.NoError(t, err)
	assert.False(t, alreadyDone)

	expectedRebate := affiliateRebateQuota(creditedQuota)
	require.Positive(t, expectedRebate)

	var reloadedInvitee User
	require.NoError(t, DB.First(&reloadedInvitee, invitee.Id).Error)
	assert.Equal(t, creditedQuota, reloadedInvitee.Quota)

	var reloadedInviter User
	require.NoError(t, DB.First(&reloadedInviter, inviter.Id).Error)
	assert.Equal(t, expectedRebate, reloadedInviter.AffQuota)
	assert.Equal(t, expectedRebate, reloadedInviter.AffHistoryQuota)
}
