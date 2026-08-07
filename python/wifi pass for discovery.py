import subprocess
import os
import json
from datetime import datetime

class WiFiScanner:
    def __init__(self):
        self.results = {
            'saved_networks': [],
            'available_networks': [],
            'current_connection': None
        }
    
    def run_command(self, command):
        """Run a command and return output"""
        try:
            result = subprocess.check_output(command, shell=True, text=True, encoding='utf-8', stderr=subprocess.DEVNULL)
            return result.strip()
        except subprocess.CalledProcessError:
            return None
    
    def get_available_networks(self):
        """Scan for available WiFi networks"""
        print("📡 Scanning for available WiFi networks...")
        
        # Use netsh to show available networks
        command = 'netsh wlan show networks mode=bssid'
        output = self.run_command(command)
        
        if output:
            networks = []
            current_ssid = None
            lines = output.split('\n')
            
            for i, line in enumerate(lines):
                line = line.strip()
                if 'SSID' in line and 'BSSID' not in line and 'Number' not in line:
                    current_ssid = line.split(':')[1].strip()
                    if current_ssid and current_ssid not in [n['SSID'] for n in networks]:
                        networks.append({
                            'SSID': current_ssid,
                            'Password': 'Unknown - Not in saved networks',
                            'Signal': 'Unknown',
                            'Status': 'Available (Not Saved)'
                        })
            
            return networks
        return []
    
    def get_network_details(self, ssid):
        """Get detailed information about a specific network"""
        command = f'netsh wlan show profile "{ssid}"'
        output = self.run_command(command)
        
        if output and 'is not found on the system' not in output:
            return 'Network profile exists'
        return 'No saved profile'
    
    def comprehensive_scan(self):
        """Perform comprehensive WiFi scan"""
        print("🛰️  Starting comprehensive WiFi scan...")
        print("=" * 60)
        
        # Get saved networks
        saved_command = 'netsh wlan show profiles'
        saved_output = self.run_command(saved_command)
        
        if saved_output:
            saved_networks = []
            for line in saved_output.split('\n'):
                if 'All User Profile' in line:
                    ssid = line.split(':')[1].strip()
                    
                    # Get password for each saved network
                    password_command = f'netsh wlan show profile "{ssid}" key=clear'
                    password_output = self.run_command(password_command)
                    
                    password = 'Not Available'
                    if password_output:
                        for p_line in password_output.split('\n'):
                            if 'Key Content' in p_line:
                                password = p_line.split(':')[1].strip()
                                break
                    
                    saved_networks.append({
                        'SSID': ssid,
                        'Password': password,
                        'Status': 'Saved'
                    })
            
            self.results['saved_networks'] = saved_networks
        
        # Get available networks
        self.results['available_networks'] = self.get_available_networks()
        
        # Get current connection
        current_command = 'netsh wlan show interfaces'
        current_output = self.run_command(current_command)
        
        if current_output:
            for line in current_output.split('\n'):
                if 'SSID' in line and 'BSSID' not in line:
                    current_ssid = line.split(':')[1].strip()
                    if current_ssid:
                        self.results['current_connection'] = {
                            'SSID': current_ssid,
                            'Status': 'Currently Connected'
                        }
                    break
    
    def generate_report(self):
        """Generate comprehensive report"""
        timestamp = datetime.now().strftime("%Y%m%d_%H%M%S")
        filename = f"comprehensive_wifi_report_{timestamp}.txt"
        
        with open(filename, 'w', encoding='utf-8') as file:
            file.write("COMPREHENSIVE WIFI NETWORK REPORT\n")
            file.write("=" * 60 + "\n")
            file.write(f"Report Generated: {datetime.now().strftime('%Y-%m-%d %H:%M:%S')}\n\n")
            
            # Current Connection
            if self.results['current_connection']:
                file.write("CURRENT CONNECTION:\n")
                file.write("-" * 40 + "\n")
                file.write(f"SSID: {self.results['current_connection']['SSID']}\n")
                file.write(f"Status: {self.results['current_connection']['Status']}\n\n")
            
            # Saved Networks
            file.write(f"SAVED NETWORKS ({len(self.results['saved_networks'])}):\n")
            file.write("-" * 40 + "\n")
            for network in self.results['saved_networks']:
                file.write(f"SSID: {network['SSID']}\n")
                file.write(f"Password: {network['Password']}\n")
                file.write(f"Status: {network['Status']}\n")
                file.write("-" * 30 + "\n")
            file.write("\n")
            
            # Available Networks (Not Saved)
            file.write(f"AVAILABLE NETWORKS (Not Saved) ({len(self.results['available_networks'])}):\n")
            file.write("-" * 40 + "\n")
            for network in self.results['available_networks']:
                file.write(f"SSID: {network['SSID']}\n")
                file.write(f"Password: {network['Password']}\n")
                file.write(f"Status: {network['Status']}\n")
                file.write("-" * 30 + "\n")
        
        return filename
    
    def display_results(self):
        """Display results in console"""
        print("\n" + "=" * 60)
        print("📊 SCAN RESULTS SUMMARY")
        print("=" * 60)
        
        if self.results['current_connection']:
            print(f"\n🔵 CURRENTLY CONNECTED:")
            print(f"   📶 {self.results['current_connection']['SSID']}")
        
        print(f"\n✅ SAVED NETWORKS ({len(self.results['saved_networks'])}):")
        for network in self.results['saved_networks']:
            print(f"   📶 {network['SSID']}")
            print(f"   🔑 Password: {network['Password']}")
        
        print(f"\n📡 AVAILABLE NETWORKS (Not Saved) ({len(self.results['available_networks'])}):")
        for network in self.results['available_networks']:
            print(f"   📶 {network['SSID']}")
            print(f"   ⚠️  Status: {network['Status']}")

def main():
    print("🛰️  Advanced WiFi Network Scanner")
    print("=" * 40)
    print("This tool will scan for:")
    print("• Currently connected WiFi")
    print("• All saved WiFi networks with passwords")
    print("• Available WiFi networks (even if not saved)")
    print("=" * 40)
    
    # Check admin privileges
    try:
        import ctypes
        is_admin = ctypes.windll.shell32.IsUserAnAdmin()
        if not is_admin:
            print("⚠️  Warning: Run as Administrator for best results")
            print("   Some network information may not be accessible\n")
    except:
        pass
    
    scanner = WiFiScanner()
    scanner.comprehensive_scan()
    scanner.display_results()
    
    # Save report
    report_file = scanner.generate_report()
    print(f"\n💾 Comprehensive report saved to:")
    print(f"   {os.path.abspath(report_file)}")
    
    print(f"\n🎯 Scan completed!")
    print(f"   • Saved networks: {len(scanner.results['saved_networks'])}")
    print(f"   • Available networks: {len(scanner.results['available_networks'])}")

if __name__ == "__main__":
    main()
