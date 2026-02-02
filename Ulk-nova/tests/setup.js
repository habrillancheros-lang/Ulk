/**
 * Jest Setup - Nova API Mocks
 *
 * Ce fichier mock les APIs Nova pour permettre les tests unitaires
 * en dehors de l'environnement Nova.
 */

// Global reference to latest mock process for testing
global.mockProcessInstance = null;

// Mock Process class
class MockProcess {
    constructor(executable, options = {}) {
        this.executable = executable;
        this.options = options;
        this.args = options.args || [];
        this.stdoutCallbacks = [];
        this.stderrCallbacks = [];
        this.exitCallbacks = [];
        this._started = false;
        this.terminated = false;
        this.stdin = {
            getWriter: () => ({
                write: jest.fn().mockResolvedValue(undefined),
                releaseLock: jest.fn()
            })
        };

        // Store reference for testing
        global.mockProcessInstance = this;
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
        this._started = true;
    }

    terminate() {
        this._started = false;
        this.terminated = true;
    }

    // Public test helpers (for integration tests)
    simulateStdout(data) {
        this.stdoutCallbacks.forEach(cb => cb(data));
    }

    simulateStderr(data) {
        this.stderrCallbacks.forEach(cb => cb(data));
    }

    simulateExit(status) {
        this.exitCallbacks.forEach(cb => cb(status));
    }

    // Legacy aliases
    _simulateStdout(data) { this.simulateStdout(data); }
    _simulateStderr(data) { this.simulateStderr(data); }
    _simulateExit(status) { this.simulateExit(status); }
}

// Mock nova global object
global.nova = {
    config: {
        get: jest.fn().mockReturnValue(null)
    },
    workspace: {
        path: '/mock/workspace',
        showInformativeMessage: jest.fn(),
        showWarningMessage: jest.fn(),
        showInputPanel: jest.fn((prompt, options, callback) => callback(null)),
        showSidebar: jest.fn()
    },
    path: {
        expandUser: (path) => path.replace('~', '/Users/mockuser'),
        join: (...parts) => parts.join('/'),
        basename: (path) => path.split('/').pop()
    },
    fs: {
        access: jest.fn().mockReturnValue(false),
        constants: {
            X_OK: 1
        }
    },
    extension: {
        path: '/mock/extension'
    },
    assistants: {
        registerAssistant: jest.fn()
    }
};

// Mock Range class (Nova API)
class MockRange {
    constructor(start, end) {
        this.start = start;
        this.end = end;
        this.empty = start === end;
    }
}

// Mock TreeView class (Nova API)
class MockTreeView {
    constructor(identifier, options = {}) {
        this.identifier = identifier;
        this.dataProvider = options.dataProvider;
    }
    dispose() {}
}

// Mock TreeItem class (Nova API)
class MockTreeItem {
    constructor(name) {
        this.name = name;
        this.descriptiveText = '';
    }
}

// Mock SidebarItem class (Nova API)
class MockSidebarItem {
    constructor(identifier) {
        this.identifier = identifier;
    }
}

// Make Nova classes available globally
global.Process = MockProcess;
global.Range = MockRange;
global.TreeView = MockTreeView;
global.TreeItem = MockTreeItem;
global.SidebarItem = MockSidebarItem;

// Mock console methods to reduce noise in tests
global.console = {
    ...console,
    log: jest.fn(),
    warn: jest.fn(),
    error: jest.fn()
};

// Export for test files
module.exports = { MockProcess, MockRange, MockTreeView, MockTreeItem, MockSidebarItem };
