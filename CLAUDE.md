# Repères pour Claude (site www.glads.fr)

Site Hugo de GLADS, publié par GitHub Pages. Fonctionnement (section /veille/, IndexNow, security.txt) : [README.md](README.md).

## Ce dépôt est public
- Tout ce qui est committé est lisible par tous, historique compris : aucun secret, aucune donnée personnelle, aucun détail interne (adresses du réseau local, noms de clients sans leur accord, notes de travail). Ce fichier aussi est public.
- Un push sur `main` publie le site (workflow `.github/workflows/hugo.yml`) : montrer à l'utilisateur tout changement de texte visible et attendre son accord avant de pousser.

## Modifier le site
- Contenu dans `content/fr/`, gabarits propres dans `layouts/` (pas de thème), styles et icônes dans `assets/`, fichiers servis tels quels dans `static/`. `public/` et `resources/` sont produits par Hugo : ne pas les modifier ni les committer.
- Vérifier avant de pousser : `hugo --gc --minify` sans erreur ni avertissement, puis regarder la page (`hugo server`, et `lynx -dump` pour ce qu'un robot lit).
- Aucune ressource tierce (police, script, image, mesure d'audience sans exemption) : tout est servi par le site. Pas de traceur soumis à consentement (Matomo, réglé selon les conditions d'exemption de la CNIL, en est exempté), donc pas de bandeau ; garder cet état.
- Conformité avant mise en ligne : mentions légales à jour (`content/fr/mentions-legales.md`, hébergeurs cités), droits sur les textes, images et polices.
- Accessibilité : toute page respecte les règles RGAA du [README.md](README.md#accessibilité-rgaa-412), à contrôler à chaque changement de gabarit, de style ou de contenu. Ne pas afficher de mention de conformité sans audit complet.
- Charte graphique de GLADS pour tout élément visuel.

## Section /veille/
- Importée du dépôt privé `veille-techno` par `scripts/sync-veille.sh <clone>` : ne pas écrire ces pages à la main. Elles restent en `noindex`, hors sitemap et hors menu, sans `Disallow` dans robots.txt.

## Échéances
- `static/.well-known/security.txt` expire (date dans le README) : le re-signer avant, et après tout changement de clé.
