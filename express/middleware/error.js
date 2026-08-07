const errorHandler = (err, req, res, next) => {
    if (err.status) {
        res.status(err.status).json({ msg: err.message });
    } else {
        // Fallback for server errors
        res.status(500).json({ msg: err.message || 'Internal Server Error' });
    }
};

export default errorHandler;
