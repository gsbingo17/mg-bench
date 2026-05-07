package datagen

import (
	"testing"
)

func TestOrderGenerator(t *testing.T) {
	gen := NewOrderGenerator(nil)
	doc := gen.Generate()

	expectedFields := []string{
		"order_id", "amount", "amount_cp", "amount_exchange_rate",
		"amount_id", "amount_price", "amount_product_id",
		"callback_time", "channel_callback_ip", "channel_code",
		"channel_country", "channel_fee", "channel_order_id",
		"channel_pay_time", "channel_sub_code", "channel_tax",
		"currency", "currency_cp", "currency_price",
		"data_updated_time",
		"extension_ext1", "extension_ext2", "extension_ext3", "extension_ext4",
		"extension_extNum1", "extension_extNum2", "extension_extNum3", "extension_extNum4",
		"extension_userPayAmount", "extension_userPayCurrency",
		"final_amount", "is_test",
		"merchant_id", "merchant_shop_code", "merchant_shop_code_partition",
		"merchant_shop_server_id", "merchant_shop_server_type",
		"optional_ad_source", "optional_package_id", "optional_params",
		"pay_status", "placed_time",
		"send_status", "send_time",
		"statistics_amount", "statistics_currency", "statistics_exchange_rate", "statistics_final_amount",
		"updated_time",
		"user_id", "user_pay_country", "user_pay_email", "user_pay_ip",
		"user_pay_phone", "user_pay_phone_last",
		"user_role", "user_role_id", "user_role_level",
		"virtual_goods", "virtual_goods_rewards", "virtual_goods_rewards_other",
	}

	found := map[string]bool{}
	for _, elem := range doc {
		found[elem.Key] = true
	}
	for _, key := range expectedFields {
		if !found[key] {
			t.Errorf("missing field %q in generated order document", key)
		}
	}
}

func TestOrderGeneratorRandomness(t *testing.T) {
	gen := NewOrderGenerator(nil)
	doc1 := gen.Generate()
	doc2 := gen.Generate()

	getVal := func(key string, isFirst bool) interface{} {
		doc := doc1
		if !isFirst {
			doc = doc2
		}
		for _, e := range doc {
			if e.Key == key {
				return e.Value
			}
		}
		return nil
	}

	if getVal("order_id", true) == getVal("order_id", false) {
		t.Error("two generated order_ids should differ")
	}
	if getVal("merchant_id", true) == getVal("merchant_id", false) {
		t.Error("two generated merchant_ids should differ")
	}
}

func TestOrderGeneratorBatch(t *testing.T) {
	gen := NewOrderGenerator(nil)
	docs := gen.GenerateBatch(50)
	if len(docs) != 50 {
		t.Errorf("batch len = %d, want 50", len(docs))
	}
}

func TestOrderGeneratorEnumOverrides(t *testing.T) {
	enums := map[string][]string{
		"currency":   {"XYZ"},
		"pay_status": {"9999"},
	}
	gen := NewOrderGenerator(enums)

	for i := 0; i < 20; i++ {
		doc := gen.Generate()
		for _, e := range doc {
			switch e.Key {
			case "currency":
				if e.Value != "XYZ" {
					t.Errorf("currency = %v, want XYZ", e.Value)
				}
			case "currency_cp", "currency_price", "statistics_currency":
				if e.Value != "XYZ" {
					t.Errorf("%s = %v, want XYZ (should match currency)", e.Key, e.Value)
				}
			case "pay_status":
				if e.Value != "9999" {
					t.Errorf("pay_status = %v, want 9999", e.Value)
				}
			}
		}
	}
}
