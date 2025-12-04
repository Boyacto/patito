// internal/frontend/grammar/gen.go
package grammar

//go:generate java -jar ../../../tools/antlr-4.13.2-complete.jar -Dlanguage=Go -listener -package gen -o ../gen Patito.g4
