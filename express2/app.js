import express from 'express';
const app = express();

//config ejs
app.set('view engine', 'ejs');
app.set('views', 'views');
app.get('/', (req, res) =>{
    res.render('index', {
        title: 'Welcome',
        message: 'Hello form the people of children earth',
        people: ['jey', 'jimmy', 'drew']
    });
});

app.listen(8000, () => console.log('Server started'));