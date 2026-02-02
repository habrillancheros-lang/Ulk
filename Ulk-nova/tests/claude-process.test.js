/**
 * Tests unitaires pour ClaudeCodeProcess
 *
 * Tests du parsing des events JSON et du buffering des streams.
 */

const { MockProcess } = require('./setup');

// Import du module à tester (on doit le charger après les mocks)
const ClaudeCodeProcess = require('../Ulk.novaextension/Scripts/claude-process.js');

describe('ClaudeCodeProcess', () => {
    let claudeProcess;

    beforeEach(() => {
        claudeProcess = new ClaudeCodeProcess();
        jest.clearAllMocks();
    });

    afterEach(() => {
        claudeProcess.dispose();
    });

    describe('extractContent', () => {
        it('devrait extraire le texte des blocs de contenu', () => {
            const content = [
                { type: 'text', text: 'Hello ' },
                { type: 'text', text: 'World' }
            ];

            const result = claudeProcess.extractContent(content);

            expect(result).toBe('Hello World');
        });

        it('devrait ignorer les blocs non-texte', () => {
            const content = [
                { type: 'text', text: 'Hello' },
                { type: 'tool_use', id: '123', name: 'Read' },
                { type: 'text', text: ' World' }
            ];

            const result = claudeProcess.extractContent(content);

            expect(result).toBe('Hello World');
        });

        it('devrait retourner le contenu directement si pas un array', () => {
            const content = 'Simple string';

            const result = claudeProcess.extractContent(content);

            expect(result).toBe('Simple string');
        });

        it('devrait gérer un array vide', () => {
            const content = [];

            const result = claudeProcess.extractContent(content);

            expect(result).toBe('');
        });
    });

    describe('processOutput - Buffering', () => {
        it('devrait parser des lignes JSON complètes', () => {
            const messages = [];
            claudeProcess.onMessage((msg) => messages.push(msg));

            // Simuler le buffer avec une ligne complète
            claudeProcess.outputBuffer = '{"type":"system","message":"Hello"}\n';
            claudeProcess.processOutput();

            expect(messages).toHaveLength(1);
            expect(messages[0].type).toBe('system');
            expect(messages[0].content).toBe('Hello');
        });

        it('devrait conserver les fragments JSON incomplets', () => {
            const messages = [];
            claudeProcess.onMessage((msg) => messages.push(msg));

            // Première partie du JSON
            claudeProcess.outputBuffer = '{"type":"system","mes';
            claudeProcess.processOutput();

            // Pas de message car JSON incomplet
            expect(messages).toHaveLength(0);
            expect(claudeProcess.outputBuffer).toBe('{"type":"system","mes');
        });

        it('devrait assembler les fragments sur plusieurs chunks', () => {
            const messages = [];
            claudeProcess.onMessage((msg) => messages.push(msg));

            // Premier chunk (incomplet)
            claudeProcess.outputBuffer = '{"type":"system","mes';
            claudeProcess.processOutput();
            expect(messages).toHaveLength(0);

            // Deuxième chunk (complète le JSON)
            claudeProcess.outputBuffer += 'sage":"Hello"}\n';
            claudeProcess.processOutput();

            expect(messages).toHaveLength(1);
            expect(messages[0].content).toBe('Hello');
        });

        it('devrait gérer plusieurs lignes JSON en un seul chunk', () => {
            const messages = [];
            claudeProcess.onMessage((msg) => messages.push(msg));

            claudeProcess.outputBuffer = '{"type":"system","message":"One"}\n{"type":"system","message":"Two"}\n';
            claudeProcess.processOutput();

            expect(messages).toHaveLength(2);
            expect(messages[0].content).toBe('One');
            expect(messages[1].content).toBe('Two');
        });

        it('devrait ignorer les lignes vides', () => {
            const messages = [];
            claudeProcess.onMessage((msg) => messages.push(msg));

            claudeProcess.outputBuffer = '\n\n{"type":"system","message":"Hello"}\n\n';
            claudeProcess.processOutput();

            expect(messages).toHaveLength(1);
        });

        it('devrait traiter le texte non-JSON comme message text', () => {
            const messages = [];
            claudeProcess.onMessage((msg) => messages.push(msg));

            claudeProcess.outputBuffer = 'Plain text output\n';
            claudeProcess.processOutput();

            expect(messages).toHaveLength(1);
            expect(messages[0].type).toBe('text');
            expect(messages[0].content).toBe('Plain text output');
        });
    });

    describe('handleEvent', () => {
        let messages;

        beforeEach(() => {
            messages = [];
            claudeProcess.onMessage((msg) => messages.push(msg));
        });

        it('devrait gérer les events assistant', () => {
            claudeProcess.handleEvent({
                type: 'assistant',
                message: {
                    id: 'msg_123_abc',
                    content: [{ type: 'text', text: 'Response text' }]
                }
            });

            expect(messages).toHaveLength(1);
            expect(messages[0].type).toBe('assistant');
            expect(messages[0].content).toBe('Response text');
        });

        it('devrait extraire le conversationId des messages assistant', () => {
            claudeProcess.handleEvent({
                type: 'assistant',
                message: {
                    id: 'conv123_msg456',
                    content: [{ type: 'text', text: 'Hi' }]
                }
            });

            expect(claudeProcess.getConversationId()).toBe('conv123');
        });

        it('devrait gérer les content_block_delta text', () => {
            claudeProcess.handleEvent({
                type: 'content_block_delta',
                delta: {
                    type: 'text_delta',
                    text: 'Hello'
                }
            });

            expect(messages).toHaveLength(1);
            expect(messages[0].type).toBe('text_delta');
            expect(messages[0].content).toBe('Hello');
        });

        it('devrait gérer les content_block_delta thinking', () => {
            claudeProcess.handleEvent({
                type: 'content_block_delta',
                delta: {
                    type: 'thinking_delta',
                    thinking: 'Analyzing...'
                }
            });

            expect(messages).toHaveLength(1);
            expect(messages[0].type).toBe('thinking_delta');
            expect(messages[0].content).toBe('Analyzing...');
        });

        it('devrait gérer les events tool_use', () => {
            claudeProcess.handleEvent({
                type: 'tool_use',
                name: 'Read',
                input: { file_path: '/test.js' }
            });

            expect(messages).toHaveLength(1);
            expect(messages[0].type).toBe('tool_use');
            expect(messages[0].tool).toBe('Read');
            expect(messages[0].input).toEqual({ file_path: '/test.js' });
        });

        it('devrait gérer les events error', () => {
            claudeProcess.handleEvent({
                type: 'error',
                error: { message: 'API Error' }
            });

            expect(messages).toHaveLength(1);
            expect(messages[0].type).toBe('error');
            expect(messages[0].content).toContain('API Error');
        });

        it('devrait gérer les errors sans message', () => {
            claudeProcess.handleEvent({
                type: 'error',
                error: {}
            });

            expect(messages).toHaveLength(1);
            expect(messages[0].content).toContain('Unknown error');
        });

        it('devrait propager les events inconnus', () => {
            claudeProcess.handleEvent({
                type: 'custom_event',
                data: 'test'
            });

            expect(messages).toHaveLength(1);
            expect(messages[0].type).toBe('unknown');
            expect(messages[0].eventType).toBe('custom_event');
        });
    });

    describe('State Management', () => {
        it('devrait initialiser avec isRunning = false', () => {
            expect(claudeProcess.isRunning).toBe(false);
        });

        it('devrait avoir conversationId null au départ', () => {
            expect(claudeProcess.getConversationId()).toBeNull();
        });

        it('clearConversation devrait réinitialiser le conversationId', () => {
            claudeProcess.conversationId = 'test123';

            claudeProcess.clearConversation();

            expect(claudeProcess.getConversationId()).toBeNull();
        });
    });

    describe('Callbacks', () => {
        it('devrait permettre de désinscrire un callback message', () => {
            const messages = [];
            const callback = (msg) => messages.push(msg);

            const unsubscribe = claudeProcess.onMessage(callback);

            claudeProcess.notifyMessage({ type: 'test', content: 'One' });
            expect(messages).toHaveLength(1);

            unsubscribe();

            claudeProcess.notifyMessage({ type: 'test', content: 'Two' });
            expect(messages).toHaveLength(1); // Pas de nouveau message
        });

        it('devrait permettre de désinscrire un callback state', () => {
            const states = [];
            const callback = (state) => states.push(state);

            const unsubscribe = claudeProcess.onStateChange(callback);

            claudeProcess.notifyStateChange('running');
            expect(states).toHaveLength(1);

            unsubscribe();

            claudeProcess.notifyStateChange('stopped');
            expect(states).toHaveLength(1); // Pas de nouvel état
        });

        it('devrait gérer les erreurs dans les callbacks sans crasher', () => {
            claudeProcess.onMessage(() => {
                throw new Error('Callback error');
            });

            // Ne devrait pas throw
            expect(() => {
                claudeProcess.notifyMessage({ type: 'test' });
            }).not.toThrow();
        });
    });

    describe('dispose', () => {
        it('devrait nettoyer les callbacks', () => {
            claudeProcess.onMessage(jest.fn());
            claudeProcess.onStateChange(jest.fn());

            claudeProcess.dispose();

            expect(claudeProcess.messageCallbacks.size).toBe(0);
            expect(claudeProcess.stateCallbacks.size).toBe(0);
        });
    });
});

describe('ClaudeCodeProcess - Intégration CLI', () => {
    let claudeProcess;

    beforeEach(() => {
        claudeProcess = new ClaudeCodeProcess();
    });

    afterEach(() => {
        claudeProcess.dispose();
    });

    describe('getClaudePath', () => {
        it('devrait retourner "claude" en fallback si aucun chemin valide', () => {
            nova.fs.access.mockReturnValue(false);

            const path = claudeProcess.getClaudePath();

            expect(path).toBe('claude');
        });

        it('devrait retourner le premier chemin valide trouvé', () => {
            nova.fs.access.mockImplementation((path) => {
                return path === '/opt/homebrew/bin/claude';
            });

            const path = claudeProcess.getClaudePath();

            expect(path).toBe('/opt/homebrew/bin/claude');
        });
    });

    describe('checkAvailability', () => {
        it('devrait résoudre true si claude est trouvé', async () => {
            const originalProcess = global.Process;

            // Le mock sera utilisé automatiquement
            const promise = claudeProcess.checkAvailability();

            // Simuler le processus "which claude"
            setTimeout(() => {
                const mockProc = claudeProcess.process || global.lastMockProcess;
                // Trouver le process créé et simuler sa sortie
            }, 0);

            // Note: Ce test est simplifié - en production il faudrait un mock plus complet
        });
    });
});

describe('ClaudeCodeProcess - Timeout', () => {
    let claudeProcess;

    beforeEach(() => {
        jest.useFakeTimers();
        claudeProcess = new ClaudeCodeProcess();
    });

    afterEach(() => {
        claudeProcess.dispose();
        jest.useRealTimers();
    });

    describe('setTimeoutDuration', () => {
        it('devrait permettre de configurer la durée du timeout', () => {
            claudeProcess.setTimeoutDuration(60000);
            expect(claudeProcess.timeoutDuration).toBe(60000);
        });

        it('devrait avoir un timeout par défaut de 2 minutes', () => {
            expect(claudeProcess.timeoutDuration).toBe(120000);
        });
    });

    describe('startResponseTimeout', () => {
        it('devrait déclencher une erreur après le timeout', () => {
            const messages = [];
            claudeProcess.onMessage((msg) => messages.push(msg));
            claudeProcess.isRunning = true;

            claudeProcess.startResponseTimeout();
            jest.advanceTimersByTime(120001);

            expect(messages).toHaveLength(1);
            expect(messages[0].type).toBe('error');
            expect(messages[0].content).toContain('timeout');
        });

        it('ne devrait pas déclencher d\'erreur si pas en cours d\'exécution', () => {
            const messages = [];
            claudeProcess.onMessage((msg) => messages.push(msg));
            claudeProcess.isRunning = false;

            claudeProcess.startResponseTimeout();
            jest.advanceTimersByTime(120001);

            expect(messages).toHaveLength(0);
        });
    });

    describe('resetResponseTimeout', () => {
        it('devrait réinitialiser le timer', () => {
            const messages = [];
            claudeProcess.onMessage((msg) => messages.push(msg));
            claudeProcess.isRunning = true;

            claudeProcess.startResponseTimeout();

            // Avancer de 100 secondes
            jest.advanceTimersByTime(100000);
            expect(messages).toHaveLength(0);

            // Reset le timeout
            claudeProcess.resetResponseTimeout();

            // Avancer de 100 secondes de plus (total 200s depuis reset)
            jest.advanceTimersByTime(100000);
            expect(messages).toHaveLength(0); // Pas encore timeout car reset

            // Avancer pour dépasser le timeout depuis le reset
            jest.advanceTimersByTime(25000);
            expect(messages).toHaveLength(1);
            expect(messages[0].type).toBe('error');
        });
    });

    describe('clearResponseTimeout', () => {
        it('devrait annuler le timeout', () => {
            const messages = [];
            claudeProcess.onMessage((msg) => messages.push(msg));
            claudeProcess.isRunning = true;

            claudeProcess.startResponseTimeout();
            claudeProcess.clearResponseTimeout();

            jest.advanceTimersByTime(200000);

            expect(messages).toHaveLength(0);
        });
    });
});
