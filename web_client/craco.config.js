const path = require('path');
module.exports = {
    webpack: {
        alias: {
            '@components': path.resolve(__dirname, 'src/components'),
            '@lib': path.resolve(__dirname, 'src/lib'),
            '@hooks': path.resolve(__dirname, 'src/hooks'),
            '@app-types': path.resolve(__dirname, 'src/types'),
            '@theme': path.resolve(__dirname, 'src/theme'),
        },
    },
};
