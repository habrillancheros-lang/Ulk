/**
 * Tests unitaires pour UlkCommandsManager
 */

const UlkCommandsManager = require('../Ulk.novaextension/Scripts/ulk-commands.js');

describe('UlkCommandsManager', () => {
    let ulkCommands;

    beforeEach(() => {
        ulkCommands = new UlkCommandsManager();
    });

    describe('commands definition', () => {
        it('devrait avoir des catégories définies', () => {
            expect(Object.keys(ulkCommands.commands).length).toBeGreaterThan(5);
        });

        it('devrait avoir des commandes dans chaque catégorie', () => {
            for (const [category, commands] of Object.entries(ulkCommands.commands)) {
                expect(commands.length).toBeGreaterThan(0);
                expect(category).toBeTruthy();
            }
        });

        it('chaque commande devrait avoir id, name, desc, icon', () => {
            const all = ulkCommands.getAllCommands();
            for (const cmd of all) {
                expect(cmd.id).toBeTruthy();
                expect(cmd.name).toBeTruthy();
                expect(cmd.desc).toBeTruthy();
                expect(cmd.icon).toBeTruthy();
            }
        });
    });

    describe('getAllCommands', () => {
        it('devrait retourner toutes les commandes flat', () => {
            const all = ulkCommands.getAllCommands();
            expect(all.length).toBeGreaterThan(30);
        });

        it('devrait inclure la catégorie dans chaque commande', () => {
            const all = ulkCommands.getAllCommands();
            for (const cmd of all) {
                expect(cmd.category).toBeTruthy();
            }
        });
    });

    describe('searchCommands', () => {
        it('devrait trouver par nom', () => {
            const results = ulkCommands.searchCommands('spec');
            expect(results.length).toBeGreaterThan(0);
            expect(results.some(r => r.name.toLowerCase().includes('spec'))).toBe(true);
        });

        it('devrait trouver par description', () => {
            const results = ulkCommands.searchCommands('accessibilité');
            expect(results.length).toBeGreaterThan(0);
        });

        it('devrait trouver par id', () => {
            const results = ulkCommands.searchCommands('a11y');
            expect(results.length).toBeGreaterThan(0);
        });

        it('devrait être case-insensitive', () => {
            const upper = ulkCommands.searchCommands('SPEC');
            const lower = ulkCommands.searchCommands('spec');
            expect(upper.length).toBe(lower.length);
        });

        it('devrait retourner un array vide si pas de résultat', () => {
            const results = ulkCommands.searchCommands('xyznonexistent');
            expect(results).toEqual([]);
        });
    });

    describe('getCommand', () => {
        it('devrait trouver une commande par id', () => {
            const cmd = ulkCommands.getCommand('spec-writer');
            expect(cmd).toBeTruthy();
            expect(cmd.name).toBe('Spec Writer');
        });

        it('devrait retourner undefined pour id inconnu', () => {
            const cmd = ulkCommands.getCommand('unknown-command');
            expect(cmd).toBeUndefined();
        });

        it('devrait trouver les commandes avec namespace', () => {
            const cmd = ulkCommands.getCommand('analyze:nuxt');
            expect(cmd).toBeTruthy();
            expect(cmd.name).toBe('Analyze Nuxt');
        });
    });

    describe('getCommandString', () => {
        it('devrait formatter les agents', () => {
            const str = ulkCommands.getCommandString('spec-writer');
            expect(str).toBe('/ulk:agents:spec-writer');
        });

        it('devrait formatter les commandes avec namespace', () => {
            const str = ulkCommands.getCommandString('analyze:nuxt');
            expect(str).toBe('/ulk:analyze:nuxt');
        });

        it('devrait formatter deploy', () => {
            const str = ulkCommands.getCommandString('deploy:vercel');
            expect(str).toBe('/ulk:deploy:vercel');
        });
    });

    describe('executeCommand', () => {
        it('devrait retourner true pour commande valide', () => {
            const result = ulkCommands.executeCommand('spec-writer');
            expect(result).toBe(true);
        });

        it('devrait retourner false pour commande invalide', () => {
            const result = ulkCommands.executeCommand('nonexistent');
            expect(result).toBe(false);
        });

        it('devrait notifier les callbacks', () => {
            const calls = [];
            ulkCommands.onExecute((data) => calls.push(data));

            ulkCommands.executeCommand('bruce');

            expect(calls.length).toBe(1);
            expect(calls[0].id).toBe('bruce');
            expect(calls[0].cmdString).toBe('/ulk:agents:bruce');
        });

        it('devrait permettre de désinscrire un callback', () => {
            const calls = [];
            const unsubscribe = ulkCommands.onExecute((data) => calls.push(data));

            ulkCommands.executeCommand('spec-writer');
            expect(calls.length).toBe(1);

            unsubscribe();
            ulkCommands.executeCommand('todo-generator');
            expect(calls.length).toBe(1); // Pas de nouvel appel
        });
    });

    describe('escapeHtml', () => {
        it('devrait échapper les caractères spéciaux', () => {
            expect(ulkCommands.escapeHtml('<script>')).toBe('&lt;script&gt;');
            expect(ulkCommands.escapeHtml('a & b')).toBe('a &amp; b');
            expect(ulkCommands.escapeHtml('"test"')).toBe('&quot;test&quot;');
            expect(ulkCommands.escapeHtml("'test'")).toBe('&#39;test&#39;');
        });
    });

    describe('generatePickerHTML', () => {
        it('devrait générer du HTML valide', () => {
            const html = ulkCommands.generatePickerHTML();
            expect(html).toContain('ulk-picker');
            expect(html).toContain('ulk-search');
            expect(html).toContain('ulk-categories');
        });

        it('devrait inclure toutes les catégories', () => {
            const html = ulkCommands.generatePickerHTML();
            for (const category of Object.keys(ulkCommands.commands)) {
                expect(html).toContain(ulkCommands.escapeHtml(category));
            }
        });

        it('devrait inclure le lien documentation', () => {
            const html = ulkCommands.generatePickerHTML();
            expect(html).toContain('https://github.com/izo/Ulk');
        });
    });

    describe('generatePickerStyles', () => {
        it('devrait générer des styles CSS', () => {
            const css = ulkCommands.generatePickerStyles();
            expect(css).toContain('.ulk-picker');
            expect(css).toContain('.ulk-command');
            expect(css).toContain('.ulk-overlay');
        });
    });

    describe('specific commands exist', () => {
        const importantCommands = [
            'spec-writer',
            'todo-generator',
            'task-runner',
            'code-auditor',
            'robocop',
            'bruce',
            'godspeed',
            'pre-release'
        ];

        it.each(importantCommands)('devrait avoir la commande %s', (cmdId) => {
            const cmd = ulkCommands.getCommand(cmdId);
            expect(cmd).toBeTruthy();
        });
    });
});
