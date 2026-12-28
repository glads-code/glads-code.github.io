// Scripts du site, servis depuis glads.fr pour respecter la CSP (script-src 'self').
// Le site reste utilisable sans JavaScript : ces scripts ne font qu'agrémenter.

// Cartes de services : halo qui suit la souris (variables CSS --mouse-x / --mouse-y).
document.addEventListener('mousemove', (e) => {
    const card = e.target.closest('.service-card');
    if (!card) return;
    const rect = card.getBoundingClientRect();
    card.style.setProperty('--mouse-x', `${e.clientX - rect.left}px`);
    card.style.setProperty('--mouse-y', `${e.clientY - rect.top}px`);
});

// Menu mobile au clavier : Échap le referme et rend le focus à son bouton ;
// il se referme aussi quand le focus passe à un élément hors du menu.
document.addEventListener('keydown', (e) => {
    const menu = document.querySelector('.nav-menu[open]');
    if (e.key !== 'Escape' || !menu) return;
    if (menu.contains(document.activeElement)) menu.querySelector('summary').focus();
    menu.open = false;
});
document.addEventListener('focusout', (e) => {
    const menu = e.target.closest('.nav-menu[open]');
    // relatedTarget nul : clic sur une zone sans focus, ou lien cliqué sous Safari.
    if (menu && e.relatedTarget && !menu.contains(e.relatedTarget)) menu.open = false;
});

document.addEventListener('click', async (e) => {
    // Menu mobile : se referme après le choix d'une rubrique.
    const menuLink = e.target.closest('.nav-menu a');
    if (menuLink) menuLink.closest('details').open = false;

    // Bouton « Copier l'adresse » (partial contact-actions.html).
    const btn = e.target.closest('[data-copy]');
    if (!btn) return;
    const label = btn.querySelector('span');
    // Zone role="status" : annonce le résultat aux lecteurs d'écran.
    const statut = btn.parentElement.querySelector('[role="status"]');
    try {
        await navigator.clipboard.writeText(btn.dataset.copy);
        label.textContent = 'Adresse copiée';
    } catch {
        label.textContent = 'Sélectionnez l\'adresse';
    }
    statut.textContent = label.textContent;
    setTimeout(() => {
        label.textContent = 'Copier l\'adresse';
        statut.textContent = '';
    }, 2500);
});
