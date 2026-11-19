package mapping

import "github.com/jackc/pgx/v5/pgtype"

// TextValue lets pgx encode a category enum inside iab_category_type[].
func (e IabCategoryType) TextValue() (pgtype.Text, error) {
	return pgtype.Text{String: string(e), Valid: true}, nil
}

// ScanText lets pgx scan a category enum inside iab_category_type[].
func (e *IabCategoryType) ScanText(v pgtype.Text) error {
	if !v.Valid {
		*e = ""
		return nil
	}
	*e = IabCategoryType(v.String)
	return nil
}
