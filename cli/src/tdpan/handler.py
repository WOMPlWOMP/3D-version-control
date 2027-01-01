import requests
import click

BASE_URL = "http://localhost:80"

class Token(click.ParamType[str]):
    name = "token"
    
    def convert(self, value, param, ctx) -> str:
        return str(value)
    
@click.command()
@click.option("-g", "--generate", is_flag=True, help="Generates token")
@click.option("-u", "--upload", type=click.Path(), help="Upload file")
@click.option("-gfs", "--get-files", type=Token(), help="Get your files id")
@click.option("-gf", "--get-file", type=Token(), help="Get your file")
def cli(generate, upload, get_files, get_file):
    pass