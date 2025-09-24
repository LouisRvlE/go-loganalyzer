#!/bin/bash

GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' 

print_header() {
    echo -e "\n${YELLOW}=================================================${NC}"
    echo -e "${YELLOW}  $1${NC}"
    echo -e "${YELLOW}=================================================${NC}"
}

run_test() {
    local test_name="$1"
    local command="$2"
    local expected_success="$3" 

    echo -e "\n--- Test: $test_name ---"
    echo "Commande: $command"

    eval $command
    local exit_code=$?

    if [ "$expected_success" = "true" ]; then
        if [ $exit_code -eq 0 ]; then
            echo -e "${GREEN}SUCCESS: La commande a réussi comme prévu.${NC}"
        else
            echo -e "${RED}FAILURE: La commande a échoué alors qu'elle aurait dû réussir (Code de sortie: $exit_code).${NC}"
        fi
    else
        if [ $exit_code -ne 0 ]; then
            echo -e "${GREEN}SUCCESS: La commande a échoué comme prévu (gestion d'erreur correcte).${NC}"
        else
            echo -e "${RED}FAILURE: La commande a réussi alors qu'elle aurait dû échouer (pas de gestion d'erreur).${NC}"
        fi
    fi
}

print_header "Étape 1: Compilation du projet"
go build -o bin/loganalyzer .
if [ $? -ne 0 ]; then
    echo -e "${RED}ERREUR: La compilation a échoué. Le script de test ne peut pas continuer.${NC}"
    exit 1
fi
echo -e "${GREEN}Compilation réussie.${NC}"

cd bin

print_header "Étape 2: Tests des cas valides"

run_test "Analyse avec un fichier de configuration spécifié" \
         "./loganalyzer analyze -c config.json" \
         "true"

run_test "Analyse avec un fichier de sortie spécifié" \
         "./loganalyzer analyze -c config.json -o custom_report.json" \
         "true"

print_header "Étape 3: Tests des cas d'erreur"

run_test "Commande invalide" \
         "./loganalyzer foobar" \
         "false"

run_test "Analyse sans configuration" \
         "./loganalyzer analyze" \
         "false"

run_test "Analyse avec un fichier de configuration inexistant" \
         "./loganalyzer analyze -c non_existent_config.json" \
         "false"

run_test "Analyse avec un flag invalide" \
         "./loganalyzer analyze --invalid-flag" \
         "false"

echo '{"log_files": ["test_logs/non_existent.log"]}' > config_nonexistent_log.json
run_test "Analyse avec un fichier de log inexistant" \
         "./loganalyzer analyze -c config_nonexistent_log.json" \
         "false"

echo '{"log_files": ["test_logs/access.log"' > config_malformed.json
run_test "Analyse avec un fichier de configuration malformé" \
         "./loganalyzer analyze -c config_malformed.json" \
         "false"

print_header "Étape 4: Nettoyage des fichiers de test"
rm -f custom_report.json specific_report.json report_empty.json report_corrupted.json
rm -f config_nonexistent_log.json config_malformed.json config_empty.json config_corrupted.json
echo "Fichiers de test supprimés."

cd ..
echo -e "\n${GREEN}Script de test terminé.${NC}"
