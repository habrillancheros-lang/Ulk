/**
 * Tests unitaires pour CommandHandler
 *
 * Tests de l'extraction de sélection et de l'envoi de contexte.
 */

const { MockProcess } = require('./setup');

// Mock sidebar et claudeProcess
const mockSidebar = {
    clearChat: jest.fn(),
    setContext: jest.fn()
};

const mockClaudeProcess = {
    sendMessage: jest.fn().mockResolvedValue(undefined),
    sendMessageWithContext: jest.fn().mockResolvedValue(undefined)
};

// Mock editor
function createMockEditor(options = {}) {
    const {
        selectedText = '',
        filePath = '/test/file.js',
        syntax = 'javascript',
        startLine = 0,
        endLine = 0,
        isEmpty = false
    } = options;

    const range = {
        start: 0,
        end: selectedText.length,
        empty: isEmpty || !selectedText
    };

    return {
        selectedRanges: isEmpty ? [] : [range],
        getTextInRange: jest.fn((r) => {
            if (r === range) return selectedText;
            return 'full file content';
        }),
        document: {
            path: filePath,
            syntax: syntax,
            length: 1000,
            getLineForPosition: jest.fn((pos) => {
                if (pos === range.start) return startLine;
                if (pos === range.end) return endLine;
                return 0;
            })
        },
        edit: jest.fn((callback) => {
            const editObj = {
                replace: jest.fn(),
                insert: jest.fn()
            };
            callback(editObj);
            return true;
        })
    };
}

// Mock nova.workspace pour les prompts
const originalShowInputPanel = nova.workspace.showInputPanel;

const CommandHandler = require('../Ulk.novaextension/Scripts/commands.js');

describe('CommandHandler', () => {
    let commandHandler;

    beforeEach(() => {
        commandHandler = new CommandHandler(mockSidebar, mockClaudeProcess);
        jest.clearAllMocks();
    });

    describe('getSelection', () => {
        it('devrait retourner null si pas d\'éditeur', () => {
            const result = commandHandler.getSelection(null);
            expect(result).toBeNull();
        });

        it('devrait retourner null si pas de sélection', () => {
            const editor = createMockEditor({ isEmpty: true });
            editor.selectedRanges = [];

            const result = commandHandler.getSelection(editor);

            expect(result).toBeNull();
        });

        it('devrait retourner null si sélection vide', () => {
            const editor = createMockEditor({ selectedText: '', isEmpty: true });

            const result = commandHandler.getSelection(editor);

            expect(result).toBeNull();
        });

        it('devrait retourner null si sélection whitespace only', () => {
            const editor = createMockEditor({ selectedText: '   \n\t  ' });
            // Simuler que trim() retourne vide
            editor.getTextInRange = jest.fn().mockReturnValue('   \n\t  ');

            const result = commandHandler.getSelection(editor);

            expect(result).toBeNull();
        });

        it('devrait extraire le texte et les lignes de sélection', () => {
            const editor = createMockEditor({
                selectedText: 'const x = 1;',
                startLine: 5,
                endLine: 5
            });

            const result = commandHandler.getSelection(editor);

            expect(result).not.toBeNull();
            expect(result.text).toBe('const x = 1;');
            expect(result.start).toBe(6); // +1 pour affichage humain
            expect(result.end).toBe(6);
        });

        it('devrait gérer les sélections multi-lignes', () => {
            const editor = createMockEditor({
                selectedText: 'function foo() {\n  return 1;\n}',
                startLine: 10,
                endLine: 12
            });

            const result = commandHandler.getSelection(editor);

            expect(result.start).toBe(11);
            expect(result.end).toBe(13);
        });
    });

    describe('newChat', () => {
        it('devrait appeler clearChat sur la sidebar', () => {
            commandHandler.newChat();

            expect(mockSidebar.clearChat).toHaveBeenCalled();
        });

        it('devrait afficher un message informatif', () => {
            commandHandler.newChat();

            expect(nova.workspace.showInformativeMessage).toHaveBeenCalledWith(
                'Started a new chat'
            );
        });
    });

    describe('sendWithContext', () => {
        it('devrait construire le message avec contexte fichier', async () => {
            const editor = createMockEditor({
                selectedText: 'const x = 1;',
                filePath: '/project/src/app.js',
                syntax: 'javascript',
                startLine: 5,
                endLine: 5
            });

            const selection = {
                text: 'const x = 1;',
                start: 6,
                end: 6
            };

            await commandHandler.sendWithContext(editor, selection, 'Explain this');

            expect(mockSidebar.setContext).toHaveBeenCalled();
            expect(mockClaudeProcess.sendMessage).toHaveBeenCalled();

            const sentMessage = mockClaudeProcess.sendMessage.mock.calls[0][0];
            expect(sentMessage).toContain('app.js');
            expect(sentMessage).toContain('javascript');
            expect(sentMessage).toContain('const x = 1;');
            expect(sentMessage).toContain('Explain this');
            expect(sentMessage).toContain('lines 6-6');
        });

        it('devrait inclure le langage dans le bloc de code', async () => {
            const editor = createMockEditor({
                selectedText: 'def foo(): pass',
                syntax: 'python'
            });

            const selection = { text: 'def foo(): pass', start: 1, end: 1 };

            await commandHandler.sendWithContext(editor, selection, 'Test');

            const sentMessage = mockClaudeProcess.sendMessage.mock.calls[0][0];
            expect(sentMessage).toContain('```python');
        });

        it('devrait utiliser plaintext si pas de syntax', async () => {
            const editor = createMockEditor({
                selectedText: 'some text',
                syntax: null
            });
            editor.document.syntax = null;

            const selection = { text: 'some text', start: 1, end: 1 };

            await commandHandler.sendWithContext(editor, selection, 'Test');

            const sentMessage = mockClaudeProcess.sendMessage.mock.calls[0][0];
            expect(sentMessage).toContain('plaintext');
        });
    });

    describe('explainCode', () => {
        it('devrait afficher warning si pas de sélection', async () => {
            const editor = createMockEditor({ isEmpty: true });
            editor.selectedRanges = [];

            await commandHandler.explainCode(editor);

            expect(nova.workspace.showWarningMessage).toHaveBeenCalledWith(
                'Please select some code first'
            );
            expect(mockClaudeProcess.sendMessage).not.toHaveBeenCalled();
        });

        it('devrait envoyer le prompt d\'explication', async () => {
            const editor = createMockEditor({
                selectedText: 'const x = 1;',
                startLine: 0,
                endLine: 0
            });

            await commandHandler.explainCode(editor);

            const sentMessage = mockClaudeProcess.sendMessage.mock.calls[0][0];
            expect(sentMessage).toContain('explain');
            expect(sentMessage).toContain('const x = 1;');
        });
    });

    describe('fixCode', () => {
        beforeEach(() => {
            // Mock le prompt input pour retourner null (skip error description)
            nova.workspace.showInputPanel = jest.fn((prompt, options, callback) => {
                callback(null);
            });
        });

        afterEach(() => {
            nova.workspace.showInputPanel = originalShowInputPanel;
        });

        it('devrait afficher warning si pas de sélection', async () => {
            const editor = createMockEditor({ isEmpty: true });
            editor.selectedRanges = [];

            await commandHandler.fixCode(editor);

            expect(nova.workspace.showWarningMessage).toHaveBeenCalled();
        });

        it('devrait envoyer le prompt de fix sans description', async () => {
            const editor = createMockEditor({
                selectedText: 'buggy code',
                startLine: 0,
                endLine: 0
            });

            await commandHandler.fixCode(editor);

            const sentMessage = mockClaudeProcess.sendMessage.mock.calls[0][0];
            expect(sentMessage).toContain('fix');
            expect(sentMessage).toContain('buggy code');
        });

        it('devrait inclure la description d\'erreur si fournie', async () => {
            nova.workspace.showInputPanel = jest.fn((prompt, options, callback) => {
                callback('TypeError: undefined is not a function');
            });

            const editor = createMockEditor({
                selectedText: 'buggy code',
                startLine: 0,
                endLine: 0
            });

            await commandHandler.fixCode(editor);

            const sentMessage = mockClaudeProcess.sendMessage.mock.calls[0][0];
            expect(sentMessage).toContain('TypeError');
        });
    });

    describe('refactorCode', () => {
        beforeEach(() => {
            nova.workspace.showInputPanel = jest.fn((prompt, options, callback) => {
                callback(null);
            });
        });

        it('devrait envoyer le prompt de refactoring', async () => {
            const editor = createMockEditor({
                selectedText: 'messy code',
                startLine: 0,
                endLine: 0
            });

            await commandHandler.refactorCode(editor);

            const sentMessage = mockClaudeProcess.sendMessage.mock.calls[0][0];
            expect(sentMessage).toContain('refactor');
        });

        it('devrait inclure les objectifs si fournis', async () => {
            nova.workspace.showInputPanel = jest.fn((prompt, options, callback) => {
                callback('improve readability');
            });

            const editor = createMockEditor({
                selectedText: 'messy code',
                startLine: 0,
                endLine: 0
            });

            await commandHandler.refactorCode(editor);

            const sentMessage = mockClaudeProcess.sendMessage.mock.calls[0][0];
            expect(sentMessage).toContain('improve readability');
        });
    });

    describe('applyCodeChanges', () => {
        it('devrait retourner false si pas d\'éditeur', async () => {
            const result = await commandHandler.applyCodeChanges(null, 'new code');
            expect(result).toBe(false);
        });

        it('devrait retourner false si pas de sélection', async () => {
            const editor = createMockEditor({ isEmpty: true });
            editor.selectedRanges = [];

            const result = await commandHandler.applyCodeChanges(editor, 'new code');

            expect(result).toBe(false);
        });

        it('devrait remplacer la sélection avec le nouveau code', async () => {
            const editor = createMockEditor({ selectedText: 'old code' });
            let replacedCode = null;

            editor.edit = jest.fn((callback) => {
                const editObj = {
                    replace: jest.fn((range, code) => {
                        replacedCode = code;
                    })
                };
                callback(editObj);
                return true;
            });

            await commandHandler.applyCodeChanges(editor, 'new code');

            expect(editor.edit).toHaveBeenCalled();
            expect(replacedCode).toBe('new code');
        });
    });

    describe('insertCode', () => {
        it('devrait retourner false si pas d\'éditeur', async () => {
            const result = await commandHandler.insertCode(null, 'code');
            expect(result).toBe(false);
        });

        it('devrait insérer le code à la position du curseur', async () => {
            const editor = createMockEditor({ selectedText: '' });
            editor.selectedRange = { start: 100 };
            let insertedCode = null;
            let insertPosition = null;

            editor.edit = jest.fn((callback) => {
                const editObj = {
                    insert: jest.fn((pos, code) => {
                        insertPosition = pos;
                        insertedCode = code;
                    })
                };
                callback(editObj);
                return true;
            });

            await commandHandler.insertCode(editor, 'inserted code');

            expect(insertPosition).toBe(100);
            expect(insertedCode).toBe('inserted code');
        });
    });
});
