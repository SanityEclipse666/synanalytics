package model

// Leaver представляет одного уволенного сотрудника из файла:
type Leaver struct {
	FullName   string //ФИО сотрудника
	Department string // Подразделение сотрудника
	Reason     string // Самое важное поле для нашего анализа - причина
}
