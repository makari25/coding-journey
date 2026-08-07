import colors from 'colors';

const logger = (req, res, next) => {
    const methodColors = {
        GET: 'green',
        POST: 'blue',
        PUT: 'yellow',
        DELETE: 'red'
    };

    // Fix: Added quotes around 'white' so it's a string
    const color = methodColors[req.method] || 'white';

    console.log(
        `${req.method} ${req.protocol}://${req.get('host')}${req.originalUrl}`[color]
    );
    next();
};

export default logger;
