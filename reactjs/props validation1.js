import React from 'react';
import logo from './logo.svg';
import './App.css';

class App extends React.Component {
  render() {
    return (
      <div>
        <h1>Hello, {this.props.name}</h1>
        <h3>Array: {this.props.propArray}</h3>
		 <h3>Bool: {this.props.propBool ? "True..." : "False..."}</h3>
		  <h3>Func: {this.props.propFunc(3)}</h3>
		   <h3>Number: {this.props.propNumber}</h3>
		    <h3>String: {this.props.propString}</h3>
      </div>
    );
  }
}
App.propTypes = {
    name: propTypes.String,	
  	propArray: propTypes.array.isRequired,
	propBool: propTypes.bool.isRequired,
	propFunc: propTypes.func,
	propNumber: propTypes.number,
	propString: propTypes.String,
	
};
App.defaultProps = {
	name: 'tutorialspoint.com',
	propArray: [1, 2, 3, 4, 5],
	propBool: true,
	PropFunc: function(e) {
		   return e
	},
	propNumber: 1,`
	propString: "String value..."
};  

export default App;
