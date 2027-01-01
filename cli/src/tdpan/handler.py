import requests
import click
import os

BASE_URL = "http://localhost:80"

class Path(click.ParamType[str]):
    name = "path"
    
    def convert(self, value, param, ctx) -> str:
        if value == "":
            return ""
        
        temp = str(value).split(":")
        if len(temp) > 2:
            click.echo("Error: not valid path")
            return ""
        
        file = ""
        
        if len(temp) == 2:
            file = value
        elif len(temp) == 1:
            bsh = str(value).split("\\")
            fsh = str(value).split("/")
            temp = os.getcwd().split("\\")
            curr = bsh if len(bsh) >= len(fsh) else fsh
            
            i = 0
            while i < len(curr):
                if curr[i] == ".":
                    pass
                elif curr[i] == "..":
                    temp.pop()
                else:
                    temp.append(curr[i])
                i += 1
            file = "\\".join(temp)
            
        try:
            with open(file) as f:
                return f.read()
        except:
            click.echo("Error: file reading failed")
            return ""
        

class Token(click.ParamType[str]):
    name = "token"
    
    def convert(self, value, param, ctx) -> str:
        return str(value)
    
@click.command()
@click.option("-g", "--generate", is_flag=True, help="Generates token")
@click.option("-t", "--token", type=Token(), default="", help="Pass your token")
@click.option("-u", "--upload", type=Path(), default="", help="Upload file")
@click.option("-gfs", "--get-files", is_flag=True, help="Get your files id")
@click.option("-gf", "--get-file", is_flag=True, help="Get your file")
def cli(generate, token, upload, get_files, get_file):
    if generate:
        response = requests.get(f"{BASE_URL}/api/token")
        if response.status_code == 201:
            token = response.headers["Token"]
            click.echo(f"token: {token}")
        else:
            click.echo("token generating failed")
    elif token != "":
        if upload != "":
            response = requests.post(f"{BASE_URL}/api/file", data=upload, headers={ "Token": token })
            if response.status_code == 200:
                click.echo("successful upload")
            else:
                click.echo("upload failed")
        elif get_files:
            pass
        elif get_file:
            pass
    else:
        click.echo("use --help for more options")