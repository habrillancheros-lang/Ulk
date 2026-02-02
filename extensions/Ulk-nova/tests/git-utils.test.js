/**
 * Tests unitaires pour GitUtils
 *
 * Tests des utilitaires git.
 */

require('./setup');

// Mock the Process class for git commands
let mockProcessCallbacks = {};
let mockProcessOutput = '';
let mockProcessError = '';
let mockProcessExitCode = 0;

// Override global Process for git tests
const OriginalProcess = global.Process;

class MockGitProcess {
    constructor(executable, options = {}) {
        this.executable = executable;
        this.options = options;
        this.stdoutCallbacks = [];
        this.stderrCallbacks = [];
        this.exitCallbacks = [];
    }

    onStdout(callback) {
        this.stdoutCallbacks.push(callback);
    }

    onStderr(callback) {
        this.stderrCallbacks.push(callback);
    }

    onDidExit(callback) {
        this.exitCallbacks.push(callback);
    }

    start() {
        // Simulate async behavior
        setTimeout(() => {
            if (mockProcessOutput) {
                this.stdoutCallbacks.forEach(cb => cb(mockProcessOutput));
            }
            if (mockProcessError) {
                this.stderrCallbacks.forEach(cb => cb(mockProcessError));
            }
            this.exitCallbacks.forEach(cb => cb(mockProcessExitCode));
        }, 0);
    }

    terminate() {}
}

const GitUtils = require('../Ulk.novaextension/Scripts/git-utils.js');

describe('GitUtils', () => {
    let gitUtils;

    beforeEach(() => {
        global.Process = MockGitProcess;
        mockProcessOutput = '';
        mockProcessError = '';
        mockProcessExitCode = 0;
        gitUtils = new GitUtils();
        gitUtils.setWorkspace('/test/workspace');
    });

    afterEach(() => {
        global.Process = OriginalProcess;
    });

    describe('isGitRepository', () => {
        it('devrait retourner true pour un repo git', async () => {
            mockProcessOutput = '.git';
            mockProcessExitCode = 0;

            const result = await gitUtils.isGitRepository();

            expect(result).toBe(true);
        });

        it('devrait retourner false si pas un repo git', async () => {
            mockProcessExitCode = 128;
            mockProcessError = 'fatal: not a git repository';

            const result = await gitUtils.isGitRepository();

            expect(result).toBe(false);
        });
    });

    describe('getCurrentBranch', () => {
        it('devrait retourner le nom de la branche', async () => {
            mockProcessOutput = 'main';
            mockProcessExitCode = 0;

            const result = await gitUtils.getCurrentBranch();

            expect(result).toBe('main');
        });

        it('devrait retourner null en cas d\'erreur', async () => {
            mockProcessExitCode = 1;

            const result = await gitUtils.getCurrentBranch();

            expect(result).toBeNull();
        });
    });

    describe('getStatus', () => {
        it('devrait parser le status git correctement', async () => {
            // Git status format: XY filename
            // X = staged status, Y = unstaged status
            mockProcessOutput = 'A  added.js\n M modified.js\nMM both.js\n?? untracked.js';
            mockProcessExitCode = 0;

            const result = await gitUtils.getStatus();

            // A = staged only (added)
            expect(result.staged).toContainEqual({ status: 'A', file: 'added.js' });
            // M in first column = staged modified
            expect(result.staged).toContainEqual({ status: 'M', file: 'both.js' });
            // M in second column = unstaged modified
            expect(result.unstaged).toContainEqual({ status: 'M', file: 'modified.js' });
            expect(result.unstaged).toContainEqual({ status: 'M', file: 'both.js' });
            // ?? = untracked
            expect(result.untracked).toContain('untracked.js');
        });

        it('devrait retourner des arrays vides si repo propre', async () => {
            mockProcessOutput = '';
            mockProcessExitCode = 0;

            const result = await gitUtils.getStatus();

            expect(result.staged).toHaveLength(0);
            expect(result.unstaged).toHaveLength(0);
            expect(result.untracked).toHaveLength(0);
        });

        it('devrait gérer les erreurs', async () => {
            mockProcessExitCode = 128;

            const result = await gitUtils.getStatus();

            expect(result.staged).toHaveLength(0);
            expect(result.unstaged).toHaveLength(0);
            expect(result.untracked).toHaveLength(0);
        });
    });

    describe('getRecentCommits', () => {
        it('devrait parser les commits récents', async () => {
            mockProcessOutput = 'abc1234|feat: add feature|John Doe|2 hours ago\ndef5678|fix: bug fix|Jane Doe|1 day ago';
            mockProcessExitCode = 0;

            const result = await gitUtils.getRecentCommits(2);

            expect(result).toHaveLength(2);
            expect(result[0]).toEqual({
                hash: 'abc1234',
                subject: 'feat: add feature',
                author: 'John Doe',
                date: '2 hours ago'
            });
        });

        it('devrait retourner un array vide en cas d\'erreur', async () => {
            mockProcessExitCode = 1;

            const result = await gitUtils.getRecentCommits();

            expect(result).toHaveLength(0);
        });
    });

    describe('getCommitStyle', () => {
        it('devrait détecter le style conventional commits', async () => {
            mockProcessOutput = 'a|feat: add feature|A|1h\nb|fix: bug|B|2h\nc|chore: update|C|3h';
            mockProcessExitCode = 0;

            const result = await gitUtils.getCommitStyle();

            expect(result).toBe('conventional');
        });

        it('devrait détecter le style plain', async () => {
            mockProcessOutput = 'a|Added feature|A|1h\nb|Fixed bug|B|2h\nc|Updated deps|C|3h';
            mockProcessExitCode = 0;

            const result = await gitUtils.getCommitStyle();

            expect(result).toBe('plain');
        });

        it('devrait détecter le style ticket', async () => {
            mockProcessOutput = 'a|[ABC-123] Add feature|A|1h\nb|[ABC-124] Fix bug|B|2h';
            mockProcessExitCode = 0;

            const result = await gitUtils.getCommitStyle();

            expect(result).toBe('ticket');
        });
    });

    describe('buildGitContext', () => {
        it('devrait retourner null si pas un repo git', async () => {
            mockProcessExitCode = 128;

            const result = await gitUtils.buildGitContext();

            expect(result).toBeNull();
        });

        it('devrait construire le contexte git', async () => {
            // First call: isGitRepository
            const calls = [];
            global.Process = class {
                constructor(exe, opts) {
                    this.opts = opts;
                    calls.push(opts.args);
                }
                onStdout(cb) { this.stdoutCb = cb; }
                onStderr(cb) {}
                onDidExit(cb) { this.exitCb = cb; }
                start() {
                    const args = this.opts.args.join(' ');
                    setTimeout(() => {
                        if (args.includes('rev-parse')) {
                            this.stdoutCb('.git');
                        } else if (args.includes('branch --show-current')) {
                            this.stdoutCb('main');
                        } else if (args.includes('status --short')) {
                            this.stdoutCb('M  file.js');
                        } else if (args.includes('diff --cached')) {
                            this.stdoutCb('+added line');
                        }
                        this.exitCb(0);
                    }, 0);
                }
            };

            const result = await gitUtils.buildGitContext();

            expect(result).toContain('Git Context');
            expect(result).toContain('Branch: main');
        });
    });

    describe('buildCommitPrompt', () => {
        it('devrait retourner une erreur si pas de fichiers staged', async () => {
            global.Process = class {
                constructor(exe, opts) { this.opts = opts; }
                onStdout(cb) { this.stdoutCb = cb; }
                onStderr(cb) {}
                onDidExit(cb) { this.exitCb = cb; }
                start() {
                    setTimeout(() => {
                        this.stdoutCb('');
                        this.exitCb(0);
                    }, 0);
                }
            };

            const result = await gitUtils.buildCommitPrompt();

            expect(result.error).toBeDefined();
            expect(result.error).toContain('No staged changes');
        });

        it('devrait construire le prompt avec les fichiers staged', async () => {
            global.Process = class {
                constructor(exe, opts) { this.opts = opts; }
                onStdout(cb) { this.stdoutCb = cb; }
                onStderr(cb) {}
                onDidExit(cb) { this.exitCb = cb; }
                start() {
                    const args = this.opts.args.join(' ');
                    setTimeout(() => {
                        if (args.includes('status')) {
                            this.stdoutCb('M  file.js\nA  new.js');
                        } else if (args.includes('diff --cached')) {
                            this.stdoutCb('+new line');
                        } else if (args.includes('log')) {
                            this.stdoutCb('abc|feat: test|A|1h');
                        }
                        this.exitCb(0);
                    }, 0);
                }
            };

            const result = await gitUtils.buildCommitPrompt();

            expect(result.error).toBeUndefined();
            expect(result.prompt).toContain('commit message');
            expect(result.prompt).toContain('file.js');
            expect(result.stagedCount).toBe(2);
        });
    });
});
