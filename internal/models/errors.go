package models

import "errors"

// ErrNotFound — repository so'ralgan yozuvni topmaganda qaytaradi.
// handler va repository ikkalasi ham shu bitta xatoni ishlatadi.
var ErrNotFound = errors.New("not found")
