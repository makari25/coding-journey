import subprocess
import os
from datetime import datetime

def get_current_wifi_password():
    """Get password for currently connected WiFi even if not permanently saved"""
    try:
        # Get currently connected WiFi SSID
        current_output = subprocess.check_output(
            ['netsh', 'wlan', 'show', 'interfaces'], 
            text=True, encoding='utf-8'
        )
        
        current_ssid = None
        for line in current_output.split('\n'):
            if 'SSID' in line and 'BSSID' not in line:
                current_ssid = line.split(':')[1].strip()
                break
        
        if current_ssid:
            print(f"Currently connected to: {current_ssid}")
            
            # Try to get password using netsh
            try:
                profile_output = subprocess.check_output(
                    ['netsh', 'wlan', 'show', 'profile', current_ssid, 'key=clear'], 
                    text=True, encoding='utf-8'
                )
                
                for line in profile_output.split('\n'):
                    if 'Key Content' in line:
                        password = line.split(':')[1].strip()
                        return {'SSID': current_ssid, 'Password': password, 'Status': 'Currently Connected'}
                
                return {'SSID': current_ssid, 'Password': 'Not Saved in Profiles', 'Status': 'Temporary Connection'}
                
            except subprocess.CalledProcessError:
                return {'SSID': current_ssid, 'Password': 'Not Available - Temporary Network', 'Status': 'Temporary Connection'}
        
        return None
        
    except Exception as e:
        print(f"Error getting current WiFi: {e}")
        return None

def get_saved_wifi_passwords():
    """Get all saved WiFi passwords"""
    try:
        profiles_output = subprocess.check_output(
            ['netsh', 'wlan', 'show', 'profiles'], 
            text=True, encoding='utf-8'
        )
        
        profiles = []
        for line in profiles_output.split('\n'):
            if 'All User Profile' in line:
                profile_name = line.split(':')[1].strip()
                profiles.append(profile_name)
        
        wifi_data = []
        for profile in profiles:
            try:
                password_output = subprocess.check_output(
                    ['netsh', 'wlan', 'show', 'profile', profile, 'key=clear'], 
                    text=True, encoding='utf-8'
                )
                
                for line in password_output.split('\n'):
                    if 'Key Content' in line:
                        password = line.split(':')[1].strip()
                        wifi_data.append({'SSID': profile, 'Password': password, 'Status': 'Saved'})
                        break
                else:
                    wifi_data.append({'SSID': profile, 'Password': 'No Password/Enterprise', 'Status': 'Saved'})
                    
            except subprocess.CalledProcessError:
                wifi_data.append({'SSID': profile, 'Password': 'Access Denied', 'Status': 'Saved'})
        
        return wifi_data
        
    except Exception as e:
        print(f"Error: {e}")
        return []

def main():
    print("WiFi Password Scanner - Complete Analysis")
    print("=" * 50)
    
    # Check if running as administrator
    try:
        import ctypes
        is_admin = ctypes.windll.shell32.IsUserAnAdmin()
        if not is_admin:
            print("⚠️  Running without administrator privileges")
            print("Some networks may not be accessible\n")
    except:
        pass
    
    all_wifi_data = []
    
    # 1. Get currently connected WiFi
    print("🔍 Checking currently connected WiFi...")
    current_wifi = get_current_wifi_password()
    if current_wifi:
        all_wifi_data.append(current_wifi)
        print(f"📶 Current: {current_wifi['SSID']} - {current_wifi['Password']}")
    else:
        print("❌ Not connected to any WiFi network")
    print()
    
    # 2. Get all saved WiFi passwords
    print("🔍 Scanning saved WiFi profiles...")
    saved_wifi = get_saved_wifi_passwords()
    all_wifi_data.extend(saved_wifi)
    
    # Display results
    print("\n" + "=" * 60)
    print("📊 SCAN RESULTS")
    print("=" * 60)
    
    for wifi in all_wifi_data:
        status_icon = "✅" if wifi['Status'] == 'Saved' else "🔵"
        print(f"{status_icon} SSID: {wifi['SSID']}")
        print(f"   Password: {wifi['Password']}")
        print(f"   Status: {wifi['Status']}")
        print("-" * 40)
    
    # Save to file
    save_to_file(all_wifi_data)

def save_to_file(wifi_data):
    """Save results to file"""
    timestamp = datetime.now().strftime("%Y%m%d_%H%M%S")
    filename = f"wifi_scan_report_{timestamp}.txt"
    
    try:
        with open(filename, 'w', encoding='utf-8') as file:
            file.write("WiFi Network Scan Report\n")
            file.write("=" * 50 + "\n")
            file.write(f"Scan Date: {datetime.now().strftime('%Y-%m-%d %H:%M:%S')}\n\n")
            
            file.write("SUMMARY:\n")
            file.write(f"Total Networks Found: {len(wifi_data)}\n")
            file.write(f"Saved Networks: {len([w for w in wifi_data if w['Status'] == 'Saved'])}\n")
            file.write(f"Temporary Networks: {len([w for w in wifi_data if w['Status'] != 'Saved'])}\n\n")
            
            file.write("DETAILED REPORT:\n")
            file.write("=" * 50 + "\n")
            
            for network in wifi_data:
                file.write(f"SSID: {network['SSID']}\n")
                file.write(f"Password: {network['Password']}\n")
                file.write(f"Status: {network['Status']}\n")
                file.write("-" * 40 + "\n")
        
        print(f"\n💾 Report saved to: {os.path.abspath(filename)}")
        
    except Exception as e:
        print(f"Error saving file: {e}")

if __name__ == "__main__":
    main()
