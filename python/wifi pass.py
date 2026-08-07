
import subproces
import os from datetime import datetime
... 
... def get_wifi_passwords_windows():
...     """Get saved WiFi passwords on Windows"""
...     try:
...         # Get all WiFi profiles
...         profiles_output = subprocess.check_output(['netsh', 'wlan', 'show', 'profiles'], 
...                                                 text=True, encoding='utf-8')
...         
...         profiles = []
...         for line in profiles_output.split('\n'):
...             if 'All User Profile' in line:
...                 profile_name = line.split(':')[1].strip()
...                 profiles.append(profile_name)
...         
...         wifi_data = []
...         print("Saved WiFi Networks and Passwords:")
...         print("=" * 50)
...         
...         for profile in profiles:
...             try:
...                 # Get password for each profile
...                 password_output = subprocess.check_output(
...                     ['netsh', 'wlan', 'show', 'profile', profile, 'key=clear'], 
...                     text=True, encoding='utf-8'
...                 )
...                 
...                 for line in password_output.split('\n'):
...                     if 'Key Content' in line:
...                         password = line.split(':')[1].strip()
...                         wifi_data.append({'SSID': profile, 'Password': password})
...                         print(f"SSID: {profile}")
...                         print(f"Password: {password}")
                        print("-" * 30)
                        break
            except subprocess.CalledProcessError:
                wifi_data.append({'SSID': profile, 'Password': 'Not Available'})
                print(f"SSID: {profile}")
                print(f"Password: Not Available")
                print("-" * 30)
        
        return wifi_data
        
    except Exception as e:
        print(f"Error: {e}")
        return []

def save_to_file(wifi_data, filename=None):
    """Save WiFi data to a file"""
    if filename is None:
        timestamp = datetime.now().strftime("%Y%m%d_%H%M%S")
        filename = f"wifi_passwords_{timestamp}.txt"
    
    try:
        with open(filename, 'w', encoding='utf-8') as file:
            file.write("Saved WiFi Networks and Passwords\n")
            file.write("=" * 50 + "\n")
            file.write(f"Generated on: {datetime.now().strftime('%Y-%m-%d %H:%M:%S')}\n\n")
            
            for network in wifi_data:
                file.write(f"SSID: {network['SSID']}\n")
                file.write(f"Password: {network['Password']}\n")
                file.write("-" * 30 + "\n")
        
        print(f"\nData saved to: {os.path.abspath(filename)}")
        return filename
    except Exception as e:
        print(f"Error saving file: {e}")
        return None

def main():
    print("WiFi Password Extractor")
    print("=" * 25)
    
    # Check if running as administrator on Windows
    try:
        import ctypes
        is_admin = ctypes.windll.shell32.IsUserAnAdmin()
        if not is_admin:
            print("Warning: For best results, run as Administrator")
    except:
        pass
    
    # Get WiFi passwords
    wifi_data = get_wifi_passwords_windows()
    
    if wifi_data:
        # Save to file
        saved_file = save_to_file(wifi_data)
        if saved_file:
            print(f"\nOperation completed successfully!")
            print(f"File location: {os.path.abspath(saved_file)}")
    else:
        print("No WiFi profiles found or error occurred.")

if __name__ == "__main__":
