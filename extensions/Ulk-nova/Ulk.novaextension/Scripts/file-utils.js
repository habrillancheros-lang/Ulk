/**
 * File Utilities for Claude Code
 * Handles file validation, binary detection, and path handling
 */

class FileUtils {
    constructor() {
        // Binary file extensions to ignore
        this.binaryExtensions = new Set([
            // Images
            '.png', '.jpg', '.jpeg', '.gif', '.bmp', '.ico', '.webp', '.svg', '.tiff',
            // Audio/Video
            '.mp3', '.mp4', '.wav', '.avi', '.mov', '.mkv', '.flac', '.ogg', '.webm',
            // Archives
            '.zip', '.tar', '.gz', '.rar', '.7z', '.bz2', '.xz',
            // Documents (binary)
            '.pdf', '.doc', '.docx', '.xls', '.xlsx', '.ppt', '.pptx',
            // Compiled/Binary
            '.exe', '.dll', '.so', '.dylib', '.bin', '.o', '.a', '.class', '.pyc',
            // Fonts
            '.ttf', '.otf', '.woff', '.woff2', '.eot',
            // Database
            '.sqlite', '.db', '.mdb',
            // Other binary
            '.DS_Store', '.lock'
        ]);

        // Max file size to read (2MB)
        this.maxFileSize = 2 * 1024 * 1024;

        // Max content length to send (50K characters)
        this.maxContentLength = 50000;
    }

    /**
     * Check if a file is binary based on extension
     */
    isBinaryFile(filePath) {
        if (!filePath) return false;

        const ext = this.getExtension(filePath).toLowerCase();
        return this.binaryExtensions.has(ext);
    }

    /**
     * Get file extension
     */
    getExtension(filePath) {
        const parts = filePath.split('.');
        return parts.length > 1 ? '.' + parts.pop() : '';
    }

    /**
     * Sanitize file path for safe handling
     * Handles special characters and normalizes the path
     */
    sanitizePath(filePath) {
        if (!filePath) return '';

        // Replace backslashes with forward slashes
        let sanitized = filePath.replace(/\\/g, '/');

        // Remove null bytes (security)
        sanitized = sanitized.replace(/\0/g, '');

        // Handle URL-encoded characters
        try {
            sanitized = decodeURIComponent(sanitized);
        } catch (e) {
            // If decoding fails, use as-is
        }

        return sanitized;
    }

    /**
     * Escape special characters in path for shell commands
     */
    escapePathForShell(filePath) {
        if (!filePath) return '';

        // Escape special shell characters
        return filePath
            .replace(/\\/g, '\\\\')
            .replace(/"/g, '\\"')
            .replace(/'/g, "\\'")
            .replace(/\$/g, '\\$')
            .replace(/`/g, '\\`')
            .replace(/!/g, '\\!')
            .replace(/\(/g, '\\(')
            .replace(/\)/g, '\\)')
            .replace(/\[/g, '\\[')
            .replace(/\]/g, '\\]')
            .replace(/\{/g, '\\{')
            .replace(/\}/g, '\\}')
            .replace(/\*/g, '\\*')
            .replace(/\?/g, '\\?')
            .replace(/ /g, '\\ ');
    }

    /**
     * Truncate content if too long
     * Returns truncated content with indicator
     */
    truncateContent(content, maxLength = null) {
        const limit = maxLength || this.maxContentLength;

        if (!content || content.length <= limit) {
            return { content, truncated: false };
        }

        // Truncate and add indicator
        const truncated = content.substring(0, limit);
        const indicator = `\n\n[... Content truncated. Original length: ${content.length} characters ...]`;

        return {
            content: truncated + indicator,
            truncated: true,
            originalLength: content.length
        };
    }

    /**
     * Check if file is readable (not binary, not too large)
     */
    async isReadableFile(filePath) {
        // Check if binary
        if (this.isBinaryFile(filePath)) {
            return {
                readable: false,
                reason: 'Binary file type'
            };
        }

        // Check file size
        try {
            const stat = nova.fs.stat(filePath);
            if (stat && stat.size > this.maxFileSize) {
                return {
                    readable: false,
                    reason: `File too large (${Math.round(stat.size / 1024)}KB, max ${Math.round(this.maxFileSize / 1024)}KB)`
                };
            }
        } catch (e) {
            // If we can't stat, try to read anyway
        }

        return { readable: true };
    }

    /**
     * Read file safely with all checks
     */
    async readFileSafe(filePath) {
        const sanitizedPath = this.sanitizePath(filePath);

        // Check if readable
        const check = await this.isReadableFile(sanitizedPath);
        if (!check.readable) {
            return {
                success: false,
                error: check.reason,
                path: sanitizedPath
            };
        }

        try {
            const file = nova.fs.open(sanitizedPath, 'r');
            let content = file.read();
            file.close();

            // Truncate if needed
            const { content: finalContent, truncated } = this.truncateContent(content);

            return {
                success: true,
                content: finalContent,
                truncated,
                path: sanitizedPath
            };
        } catch (error) {
            return {
                success: false,
                error: error.message || 'Failed to read file',
                path: sanitizedPath
            };
        }
    }

    /**
     * Get file info for display
     */
    getFileInfo(filePath) {
        const sanitizedPath = this.sanitizePath(filePath);
        const extension = this.getExtension(sanitizedPath);
        const fileName = sanitizedPath.split('/').pop();
        const isBinary = this.isBinaryFile(sanitizedPath);

        return {
            path: sanitizedPath,
            name: fileName,
            extension,
            isBinary
        };
    }

    /**
     * Filter array of file paths to only include readable files
     */
    filterReadableFiles(filePaths) {
        return filePaths.filter(path => {
            const sanitized = this.sanitizePath(path);
            return !this.isBinaryFile(sanitized);
        });
    }
}

// Export for Nova
if (typeof module !== "undefined") {
    module.exports = FileUtils;
}
