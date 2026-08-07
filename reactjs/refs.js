import React from 'react';
import './App.css';
import ReactDOM from 'react-dom/client';

class App extends React.Component {
	constructor(props) {
		super(props);
		
		this.state = {
			data: ''
		}
		this.myInputRef=React.createRef();
		this.updateState = this.updateState.bind(this);
		this.clearInput = this.clearInput.bind(this);
	}
	updateState(e) {
		this.setState({data: e.target.value});
		
	}
	clearInput () {
		this.setState({data: ''});
		this.myInputRef.current.focus();
		
	}
	
  render() {
    return (
      <div>
        <input type = "text" value = {this.state.data}
		onChange = {this.updateState} ref = {this.myInputRef} />
		<h4>{this.state.data}</h4>
		 <button onClick = {this.clearInput}>CLEAR</button>
      </div>
    );
  }
}
export default App;
