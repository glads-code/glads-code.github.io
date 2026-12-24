# Site www.glads.fr

Site Hugo (gabarits propres dans `layouts/`, sans thème ; police auto-hébergée dans `static/fonts/`, icônes SVG intégrées aux pages (`assets/icons/`, partial `icon.html`, shortcode `{{< icon "bi/nom" >}}`), aucune ressource tierce), déployé sur GitHub Pages par `.github/workflows/` à chaque push sur `main` (le dossier `public/` n'est pas versionné).

## Section /veille/ (non référencée)

- Résumés quotidiens de veille (`/veille/resumes/AAAA-MM-JJ/`), publiés pour être lus depuis les notifications ntfy. Sommaire : `/veille/`.
- Source : dépôt privé `glads-code/veille-techno`. Import : `scripts/sync-veille.sh <clone veille-techno>`, puis commit et push. Les revues des projets et la liste des décisions en attente restent dans le dépôt privé : le script ne les importe pas.
- Non référencées : `<meta name="robots" content="noindex, nofollow">` (layout `layouts/veille/single.html`), `sitemap.disable` dans chaque page, aucun lien depuis le menu ou le pied de page.
- Pas de `Disallow` dans robots.txt : il empêcherait Google de lire la balise noindex, et une URL bloquée mais découverte peut quand même être indexée.
- Ces pages sont publiques : n'y mettre aucun secret ni donnée personnelle.

## IndexNow (Bing, Yandex, Seznam, Naver)

- Après chaque déploiement, le job `indexnow` de `.github/workflows/hugo.yml` envoie les URL du sitemap (hors `/veille/`) à `api.indexnow.org`. Aucun compte n'est nécessaire.
- La clé est publique par conception (ce n'est pas un secret) : `static/<clé>.txt`, dont le contenu est la clé elle-même. Pour la changer, renommer ce fichier et mettre à jour `INDEXNOW_KEY` dans le workflow.
- Google n'utilise pas IndexNow.

## security.txt (RFC 9116)

- `static/.well-known/security.txt`, signé en clair avec la sous-clé [S] de contact@glads.fr.
- **Expire le 2027-09-25** : avant cette date, mettre à jour `Expires:` (un an au plus) et re-signer :
  `gpg --local-user '47396D7E43F4792C2CF89E2BE33DF3F3AAF30EA9!' --clearsign` sur le texte non signé.
- À re-signer aussi après tout changement de clé ou d'adresse de la clé publique.

## Fiche contact (static/glads.vcf)

vCard 3.0 (la mieux importée par iOS et Android), téléchargée par le bouton
« Enregistrer le contact ». Ne pas la modifier à la main : changer
`scripts/vcard/lignes.txt` (une propriété par ligne, `PHOTO` remplacée par le
logo), puis régénérer :

```bash
go run scripts/vcard/photo.go static/img/icon-512.png /tmp/glads.jpg 85
go run scripts/vcard/assemble.go scripts/vcard/lignes.txt /tmp/glads.jpg > static/glads.vcf
```

`assemble.go` replie les lignes à 75 octets et écrit en CRLF (exigé par la
RFC, comme le garde `.gitattributes`). Mettre à jour `REV` à chaque changement.
