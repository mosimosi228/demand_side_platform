package load

import (
	"ad-network/demand/internal/domain"
	"ad-network/demand/internal/infra/db/maps"
)

func formatOf(v mapping.FormatType) domain.Format {
	switch v {
	case mapping.FormatTypeUrl:
		return domain.FormatURL
	case mapping.FormatTypeVideo:
		return domain.FormatVideo
	case mapping.FormatTypeNative:
		return domain.FormatNative
	case mapping.FormatTypeDisplay:
		return domain.FormatDisplay
	default:
		return 0
	}
}

func kindOf(v mapping.AuctionType) domain.AuctionKind {
	switch v {
	case mapping.AuctionTypePmp:
		return domain.AuctionPMP
	case mapping.AuctionTypeOa:
		return domain.AuctionOA
	case mapping.AuctionTypePg:
		return domain.AuctionPG
	default:
		return 0
	}
}

func statusOf(v mapping.StatusType) domain.Status {
	switch v {
	case mapping.StatusTypeActive:
		return domain.StatusActive
	case mapping.StatusTypeInactive:
		return domain.StatusInactive
	case mapping.StatusTypeBlocked:
		return domain.StatusBlocked
	case mapping.StatusTypeDeleted:
		return domain.StatusDeleted
	case mapping.StatusTypeModerated:
		return domain.StatusModerated
	default:
		return 0
	}
}

func paymentOf(v mapping.PaymentModelType) domain.Payment {
	switch v {
	case mapping.PaymentModelTypePerShow:
		return domain.PaymentPerShow
	case mapping.PaymentModelTypePerClick:
		return domain.PaymentPerClick
	default:
		return 0
	}
}

func categoriesOf(raw []mapping.IabCategoryType) domain.Categories {
	var out domain.Categories
	for _, item := range raw {
		switch item {
		case mapping.IabCategoryTypeIAB24:
			out |= domain.CategoryIAB24
		case mapping.IabCategoryTypeIAB253:
			out |= domain.CategoryIAB25_3
		case mapping.IabCategoryTypeIAB19:
			out |= domain.CategoryIAB19
		case mapping.IabCategoryTypeIAB18:
			out |= domain.CategoryIAB18
		case mapping.IabCategoryTypeIAB17:
			out |= domain.CategoryIAB17
		case mapping.IabCategoryTypeIAB16:
			out |= domain.CategoryIAB16
		case mapping.IabCategoryTypeIAB15:
			out |= domain.CategoryIAB15
		case mapping.IabCategoryTypeIAB14:
			out |= domain.CategoryIAB14
		case mapping.IabCategoryTypeIAB13:
			out |= domain.CategoryIAB13
		case mapping.IabCategoryTypeIAB12:
			out |= domain.CategoryIAB12
		case mapping.IabCategoryTypeIAB9:
			out |= domain.CategoryIAB9
		case mapping.IabCategoryTypeIAB8:
			out |= domain.CategoryIAB8
		case mapping.IabCategoryTypeIAB7:
			out |= domain.CategoryIAB7
		case mapping.IabCategoryTypeIAB3:
			out |= domain.CategoryIAB3
		case mapping.IabCategoryTypeIAB2:
			out |= domain.CategoryIAB2
		}
	}
	return out
}
