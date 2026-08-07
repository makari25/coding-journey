import React from 'react';
import logo from './logo.svg';
import './App.css';

class App extends React.Component {
  render() {
    return (
      <div>
        <h1>{this.props.headerText}</h1>
        <h2>{this.props.content}</h2>
      </div>
    );
  }
}

export default App;
   
   
   
   
   
   new
   
   
   import React from 'react';
import ReactDOM from 'react-dom/client';
import './index.css';
import App from './App';
import reportWebVitals from './reportWebVitals';

const root = ReactDOM.createRoot(document.getElementById('root'));

root.render(
  <React.StrictMode>
    <App headerText="my heading" content="the content is here....." />
  </React.StrictMode>
);

reportWebVitals();
