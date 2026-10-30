# utils

Bibliothèque Go personnelle, module `github.com/mgarnier-home/utils`. Elle est utilisée par
`orchestrator-cli` et `autoscaler`.

## Paquets

| Paquet      | Rôle                                                                    |
| ----------- | ----------------------------------------------------------------------- |
| `buildinfo` | version, commit et date injectés à la compilation (`-ldflags -X`), commit et date lus dans les infos VCS du binaire à défaut |
| `colors`    | conversion HSL → hexadécimal, couleur stable à partir d'une chaîne      |
| `common`    | petits utilitaires : variables d'environnement, copie, données aléatoires |
| `config`    | `GetConfig` : remplit une structure depuis l'environnement (étiquettes `key`, `required`, `default-value`) |
| `dockerssh` | client Docker à travers SSH                                             |
| `http`      | middlewares (journal, CORS, jeton d'API) et réponses YAML ou texte      |
| `logger`    | journalisation de l'application et par composant                        |
| `ntfy`      | envoi de notifications                                                  |
| `os`        | exécution de commandes système (sortie, flux), existence de fichier     |
| `s3`        | client S3 (bucket seaweedfs)                                            |
| `ssh`       | client SSH, SCP et SFTP                                                 |
| `version`   | route `/version` (JSON : version, commit, date) et analyse de versions sémantiques |

## Publication

Un changement ici n'atteint les autres repos qu'après un tag `vX.Y.Z` poussé sur ce repo, puis
une montée de version dans leur `go.mod`. Tu ne crées ni ne pousses de tag : dis au propriétaire
qu'un tag est nécessaire et quels repos devront monter de version.

## Compatibilité

Les fonctions et types exportés sont une API publique. Avant de changer une signature ou d'en
supprimer une, cherche ses usages dans `/mnt/dev/orchestrator-cli` et `/mnt/dev/autoscaler` et
signale la rupture.

## Tests

Seul `logger` a des tests aujourd'hui. Toute nouvelle logique arrive avec ses tests, écrits avant
l'implémentation.

## Définition de « terminé »

`go build ./...`, `go vet ./...` et `go test ./...` passent. Version de Go dans `.tool-versions`
(asdf).
