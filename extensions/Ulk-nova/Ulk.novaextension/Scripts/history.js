/**
 * History Manager for Claude Code
 * Handles conversation persistence in ~/.claude-code-nova/history/
 */

class HistoryManager {
    constructor() {
        this.baseDir = nova.path.expanduser("~/.claude-code-nova");
        this.historyDir = nova.path.join(this.baseDir, "history");
        this.maxConversations = 50;
        this.maxMessagesPerConversation = 100;
        this.currentConversationId = null;

        this.ensureDirectories();
    }

    /**
     * Ensure required directories exist
     */
    ensureDirectories() {
        try {
            if (!nova.fs.access(this.baseDir, nova.fs.constants.F_OK)) {
                nova.fs.mkdir(this.baseDir);
            }
            if (!nova.fs.access(this.historyDir, nova.fs.constants.F_OK)) {
                nova.fs.mkdir(this.historyDir);
            }
        } catch (err) {
            console.error("Failed to create history directories:", err);
        }
    }

    /**
     * Generate a unique conversation ID
     */
    generateId() {
        const timestamp = Date.now();
        const random = Math.random().toString(36).substring(2, 8);
        return `${timestamp}-${random}`;
    }

    /**
     * Get the file path for a conversation
     */
    getConversationPath(id) {
        return nova.path.join(this.historyDir, `${id}.json`);
    }

    /**
     * Create a new conversation
     */
    createConversation(title = null) {
        const id = this.generateId();
        const conversation = {
            id: id,
            title: title || "New Conversation",
            created: new Date().toISOString(),
            updated: new Date().toISOString(),
            messages: []
        };

        this.currentConversationId = id;
        this.saveConversation(conversation);
        this.cleanupOldConversations();

        return conversation;
    }

    /**
     * Save a conversation to disk
     */
    saveConversation(conversation) {
        try {
            const path = this.getConversationPath(conversation.id);
            const content = JSON.stringify(conversation, null, 2);

            const file = nova.fs.open(path, "w");
            file.write(content);
            file.close();
        } catch (err) {
            console.error("Failed to save conversation:", err);
        }
    }

    /**
     * Load a conversation from disk
     */
    loadConversation(id) {
        try {
            const path = this.getConversationPath(id);
            if (!nova.fs.access(path, nova.fs.constants.F_OK)) {
                return null;
            }

            const file = nova.fs.open(path, "r");
            const content = file.read();
            file.close();

            return JSON.parse(content);
        } catch (err) {
            console.error("Failed to load conversation:", err);
            return null;
        }
    }

    /**
     * Add a message to the current conversation
     */
    addMessage(role, content) {
        if (!this.currentConversationId) {
            this.createConversation();
        }

        const conversation = this.loadConversation(this.currentConversationId);
        if (!conversation) return;

        const message = {
            role: role,
            content: content,
            timestamp: new Date().toISOString()
        };

        conversation.messages.push(message);
        conversation.updated = new Date().toISOString();

        // Auto-title from first user message
        if (role === "user" && conversation.messages.length === 1) {
            conversation.title = this.generateTitle(content);
        }

        // Limit messages per conversation
        if (conversation.messages.length > this.maxMessagesPerConversation) {
            conversation.messages = conversation.messages.slice(-this.maxMessagesPerConversation);
        }

        this.saveConversation(conversation);
    }

    /**
     * Generate a title from the first message
     */
    generateTitle(content) {
        const maxLength = 50;
        let title = content.trim().split("\n")[0];

        if (title.length > maxLength) {
            title = title.substring(0, maxLength - 3) + "...";
        }

        return title || "New Conversation";
    }

    /**
     * Get the current conversation
     */
    getCurrentConversation() {
        if (!this.currentConversationId) {
            return null;
        }
        return this.loadConversation(this.currentConversationId);
    }

    /**
     * List all conversations (sorted by most recent)
     */
    listConversations() {
        try {
            const files = nova.fs.listdir(this.historyDir);
            const conversations = [];

            for (const file of files) {
                if (!file.endsWith(".json")) continue;

                const id = file.replace(".json", "");
                const conversation = this.loadConversation(id);

                if (conversation) {
                    conversations.push({
                        id: conversation.id,
                        title: conversation.title,
                        created: conversation.created,
                        updated: conversation.updated,
                        messageCount: conversation.messages.length
                    });
                }
            }

            // Sort by updated date, most recent first
            conversations.sort((a, b) => new Date(b.updated) - new Date(a.updated));

            return conversations;
        } catch (err) {
            console.error("Failed to list conversations:", err);
            return [];
        }
    }

    /**
     * Switch to an existing conversation
     */
    switchConversation(id) {
        const conversation = this.loadConversation(id);
        if (conversation) {
            this.currentConversationId = id;
            return conversation;
        }
        return null;
    }

    /**
     * Delete a conversation
     */
    deleteConversation(id) {
        try {
            const path = this.getConversationPath(id);
            if (nova.fs.access(path, nova.fs.constants.F_OK)) {
                nova.fs.remove(path);
            }

            if (this.currentConversationId === id) {
                this.currentConversationId = null;
            }
        } catch (err) {
            console.error("Failed to delete conversation:", err);
        }
    }

    /**
     * Clean up old conversations beyond the limit
     */
    cleanupOldConversations() {
        const conversations = this.listConversations();

        if (conversations.length > this.maxConversations) {
            const toDelete = conversations.slice(this.maxConversations);
            for (const conv of toDelete) {
                this.deleteConversation(conv.id);
            }
        }
    }

    /**
     * Get the most recent conversation or create a new one
     */
    getOrCreateCurrentConversation() {
        if (this.currentConversationId) {
            const current = this.loadConversation(this.currentConversationId);
            if (current) return current;
        }

        const conversations = this.listConversations();
        if (conversations.length > 0) {
            return this.switchConversation(conversations[0].id);
        }

        return this.createConversation();
    }

    /**
     * Clear current conversation (start fresh without deleting)
     */
    clearCurrentConversation() {
        this.currentConversationId = null;
    }

    /**
     * Export conversation to Markdown
     */
    exportToMarkdown(id) {
        const conversation = this.loadConversation(id);
        if (!conversation) return null;

        let markdown = `# ${conversation.title}\n\n`;
        markdown += `_Created: ${conversation.created}_\n\n`;
        markdown += `---\n\n`;

        for (const msg of conversation.messages) {
            const role = msg.role === "user" ? "**You**" : "**Claude**";
            markdown += `${role}:\n\n${msg.content}\n\n---\n\n`;
        }

        return markdown;
    }
}

// Export for Nova
if (typeof module !== "undefined") {
    module.exports = { HistoryManager };
}
