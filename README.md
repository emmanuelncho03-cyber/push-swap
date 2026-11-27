# Push-Swap

Ce projet contient deux programmes Go qui trient une liste d'entiers à l'aide
de deux piles et des opérations autorisées par le sujet :

- `push-swap` calcule et affiche les opérations qui trient la pile `a` par ordre
  croissant.
- `checker` lit des opérations sur l'entrée standard, les applique aux piles,
  puis affiche `OK` si la pile `a` est triée et que la pile `b` est vide.

Le premier entier fourni se trouve au sommet de la pile `a`. Les nombres
peuvent être donnés dans un seul argument séparé par des espaces ou dans
plusieurs arguments. Les valeurs non entières et les doublons provoquent
`Error` sur la sortie d'erreur. Sans argument, les programmes n'affichent rien.

Les identifiants manquants ne sont pas rejetés : ils restent visibles dans la
séquence triée afin que l'analyste puisse les examiner.

## Ouvrir et compiler dans VS Code

Ouvre le dossier `push-swap` dans VS Code. Avec Go installé, ouvre **Terminal →
New Terminal**, puis compile les deux programmes depuis ce dossier :

```powershell
go build -o push-swap.exe ./cmd/push-swap
go build -o checker.exe ./cmd/checker
```

Tu peux aussi lancer un programme sans créer d'exécutable :

```powershell
go run ./cmd/push-swap "4 67 3 87 23"
```

Pour vérifier la liste d'opérations produite :

```powershell
$arguments = "4 67 3 87 23"
go run ./cmd/push-swap $arguments | go run ./cmd/checker $arguments
```

Le résultat attendu est `OK`. Une suite d'opérations valide qui ne trie pas la
pile, ou qui laisse des valeurs dans `b`, produit `KO`. Une instruction inconnue
ou mal formée produit `Error` sur la sortie d'erreur.

## Méthode de tri

Pour six valeurs ou moins, le programme explore les opérations autorisées et
renvoie une suite de longueur minimale. Pour les listes plus grandes, il
remplace les valeurs par leur rang, puis utilise le tri radix binaire avec les
opérations `pb`, `pa` et `ra`. Cette méthode trie de façon déterministe les
valeurs de type `int`, mais ne garantit pas la suite globalement la plus courte
au-delà de six valeurs.

Le projet utilise uniquement la bibliothèque standard de Go. Le parseur et la
gestion des piles partagés sont dans `internal/`; chaque exécutable a son propre
point d'entrée dans `cmd/`.

Pour lancer les tests unitaires :

```powershell
go test ./...
```
