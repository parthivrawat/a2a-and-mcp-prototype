#!/usr/bin/env python3
"""
A2A + MCP MVP CLI
Command-line interface for interacting with the A2A + MCP MVP server.
"""

import argparse
import json
import sys
import requests
import sseclient
from typing import Dict, Any, Optional
from urllib.parse import urljoin
from datetime import datetime

# Color and formatting support
try:
    from colorama import init, Fore, Back, Style
    init(autoreset=True)
    HAS_COLOR = True
except ImportError:
    HAS_COLOR = False
    class Fore:
        GREEN = ''
        RED = ''
        YELLOW = ''
        BLUE = ''
        CYAN = ''
        MAGENTA = ''
        WHITE = ''
        LIGHTBLACK_EX = ''
    class Back:
        BLACK = ''
    class Style:
        BRIGHT = ''
        DIM = ''
        RESET_ALL = ''

# Rich formatting support
try:
    from rich.console import Console
    from rich.table import Table
    from rich.panel import Panel
    from rich.progress import Progress, SpinnerColumn, TextColumn
    from rich.json import Pretty
    from rich.text import Text
    from rich import box
    console = Console()
    HAS_RICH = True
except ImportError:
    HAS_RICH = False
    console = None


class OutputFormatter:
    """Handles output formatting with rich/fallback support."""
    
    @staticmethod
    def print_table(headers: list, rows: list, title: str = ""):
        """Print data as a table."""
        if HAS_RICH:
            table = Table(show_header=True, header_style="bold magenta", box=box.ROUNDED)
            for header in headers:
                table.add_column(header)
            for row in rows:
                table.add_row(*[str(cell) for cell in row])
            console.print(table)
        else:
            if title:
                print(f"\n{Fore.BLUE}{Style.BRIGHT}{title}{Style.RESET_ALL}")
            for row in rows:
                print("  ".join(str(cell) for cell in row))
    
    @staticmethod
    def print_panel(content: str, title: str, border_style: str = "green"):
        """Print content in a panel."""
        if HAS_RICH:
            console.print(Panel(content, title=title, border_style=border_style))
        else:
            color = Fore.GREEN if border_style == "green" else Fore.RED
            print(f"\n{color}{title}:{Style.RESET_ALL}")
            print(content)
    
    @staticmethod
    def print_json(data: Any):
        """Print JSON data with formatting."""
        if HAS_RICH:
            console.print(Pretty(data))
        else:
            print(json.dumps(data, indent=2))
    
    @staticmethod
    def print_colored(text: str, color: str):
        """Print text with color."""
        if HAS_RICH:
            console.print(f"[{color}]{text}[/{color}]")
        else:
            color_map = {
                'green': Fore.GREEN,
                'red': Fore.RED,
                'yellow': Fore.YELLOW,
                'cyan': Fore.CYAN,
                'blue': Fore.BLUE,
                'white': Fore.WHITE,
            }
            print(f"{color_map.get(color, '')}{text}{Style.RESET_ALL}")


def extract_parameters_from_schema(schema: Dict) -> str:
    """Extract parameter names from JSON schema, marking required params with asterisk."""
    if "properties" in schema:
        param_names = list(schema["properties"].keys())
        required = schema.get("required", [])
        return ", ".join([f"{p}*" if p in required else p for p in param_names])
    elif "type" in schema:
        return schema["type"]
    return "None"


class MVPCli:
    """Client for interacting with the A2A + MCP MVP server."""
    
    def __init__(self, base_url: str = "http://localhost:8080"):
        self.base_url = base_url
        self.session = requests.Session()
        self.session.headers.update({"Content-Type": "application/json"})
        self.formatter = OutputFormatter()
    
    def _print_success(self, message: str):
        """Print success message with color."""
        if HAS_RICH:
            console.print(f"[green]✓[/green] {message}")
        else:
            print(f"{Fore.GREEN}✓{Style.RESET_ALL} {message}")
    
    def _print_error(self, message: str):
        """Print error message with color."""
        if HAS_RICH:
            console.print(f"[red]✗[/red] {message}")
        else:
            print(f"{Fore.RED}✗{Style.RESET_ALL} {message}", file=sys.stderr)
    
    def _print_info(self, message: str):
        """Print info message with color."""
        if HAS_RICH:
            console.print(f"[cyan]ℹ[/cyan] {message}")
        else:
            print(f"{Fore.CYAN}ℹ{Style.RESET_ALL} {message}")
    
    def _print_warning(self, message: str):
        """Print warning message with color."""
        if HAS_RICH:
            console.print(f"[yellow]⚠[/yellow] {message}")
        else:
            print(f"{Fore.YELLOW}⚠{Style.RESET_ALL} {message}")
    
    def _print_header(self, title: str):
        """Print section header."""
        if HAS_RICH:
            console.print(f"\n[bold blue]{title}[/bold blue]")
        else:
            print(f"\n{Fore.BLUE}{Style.BRIGHT}{title}{Style.RESET_ALL}")
    
    def _handle_request_error(self, error: requests.exceptions.RequestException, endpoint: str):
        """Handle HTTP request errors with helpful messages."""
        self._print_error(f"Request failed: {error}")
        if "Connection refused" in str(error):
            self._print_info("Make sure the MVP server is running")
            self._print_info("Try: cd mvp && go run ./cmd/server")
        elif "404" in str(error):
            self._print_info(f"Endpoint not found: {endpoint}")
            self._print_info("Check that the server is running the correct version")
        sys.exit(1)
    
    def _execute_http_request(self, method: str, url: str, data: Optional[Dict] = None) -> requests.Response:
        """Execute HTTP request based on method."""
        method_upper = method.upper()
        if method_upper == "GET":
            return self.session.get(url)
        elif method_upper == "POST":
            return self.session.post(url, json=data)
        else:
            raise ValueError(f"Unsupported HTTP method: {method}")
    
    def _make_request(self, method: str, endpoint: str, data: Optional[Dict] = None, show_progress: bool = False) -> Dict[str, Any]:
        """Make an HTTP request to the MVP server."""
        url = urljoin(self.base_url, endpoint)
        
        if show_progress and HAS_RICH:
            with Progress(
                SpinnerColumn(),
                TextColumn("[progress.description]{task.description}"),
                console=console,
                transient=True,
            ) as progress:
                task = progress.add_task(f"{method} {endpoint}...", total=None)
                try:
                    response = self._execute_http_request(method, url, data)
                    response.raise_for_status()
                    progress.update(task, description=f"{method} {endpoint} - Complete")
                    return response.json()
                except requests.exceptions.RequestException as e:
                    progress.update(task, description=f"{method} {endpoint} - Failed")
                    self._handle_request_error(e, endpoint)
        else:
            try:
                response = self._execute_http_request(method, url, data)
                response.raise_for_status()
                return response.json()
            except requests.exceptions.RequestException as e:
                self._handle_request_error(e, endpoint)
    
    def health(self) -> Dict[str, Any]:
        """Check server health."""
        return self._make_request("GET", "/health")
    
    def query(self, query_text: str, show_progress: bool = False) -> Dict[str, Any]:
        """Send a query to the orchestrator."""
        return self._make_request("POST", "/query", {"text": query_text}, show_progress=show_progress)
    
    def list_tools(self, show_progress: bool = False) -> Dict[str, Any]:
        """List available MCP tools."""
        return self._make_request("GET", "/mcp/tools", show_progress=show_progress)
    
    def invoke_tool(self, tool_name: str, arguments: Dict[str, Any], show_progress: bool = False) -> Dict[str, Any]:
        """Invoke a specific MCP tool."""
        return self._make_request("POST", "/mcp/invoke", {
            "name": tool_name,
            "arguments": arguments
        }, show_progress=show_progress)
    
    def stream_events(self):
        """Stream SSE events from the server."""
        url = urljoin(self.base_url, "/mcp/events")
        try:
            response = self.session.get(url, stream=True)
            response.raise_for_status()
            
            self._print_info(f"Connected to {url}")
            self._print_info("Press Ctrl+C to stop streaming\n")
            
            client = sseclient.SSEClient(response)
            event_count = 0
            
            for event in client.events():
                event_count += 1
                timestamp = datetime.now().strftime("%H:%M:%S")
                
                if event.data:
                    try:
                        data = json.loads(event.data)
                        event_type = event.event or 'message'
                        
                        if HAS_RICH:
                            # Rich formatting
                            event_color = {
                                'reasoning': 'yellow',
                                'agent_call': 'blue',
                                'tool_call': 'cyan',
                                'tool_result': 'green',
                                'final': 'magenta',
                                'error': 'red',
                            }.get(event_type, 'white')
                            
                            console.print(f"[dim]{timestamp}[/dim] [{event_color}]●[/] [{event_color}]{event_type}[/]:")
                            console.print(Pretty(data), overflow="fold")
                        else:
                            # Fallback formatting
                            print(f"{timestamp} [{event_type}]")
                            print(json.dumps(data, indent=2))
                        
                        print()  # Spacing between events
                    except json.JSONDecodeError:
                        if HAS_RICH:
                            console.print(f"[dim]{timestamp}[/dim] [white]●[/] message: {event.data}")
                        else:
                            print(f"{timestamp} message: {event.data}")
                        print()
                    
                    if event_count % 10 == 0:
                        self._print_info(f"Received {event_count} events...")
                        
        except requests.exceptions.RequestException as e:
            self._print_error(f"Streaming failed: {e}")
            sys.exit(1)
        except KeyboardInterrupt:
            self._print_info(f"\nStreaming stopped. Total events received: {event_count}")


def parse_key_value_args(args_list: list, cli: MVPCli) -> Dict[str, Any]:
    """Parse key=value argument pairs into a dictionary."""
    arguments = {}
    if args_list:
        for arg in args_list:
            if '=' in arg:
                key, value = arg.split('=', 1)
                try:
                    arguments[key] = json.loads(value)
                except json.JSONDecodeError:
                    arguments[key] = value
            else:
                cli._print_warning(f"Ignoring invalid argument format: {arg} (use key=value)")
    return arguments


def cmd_health(args):
    """Handle health check command."""
    cli = MVPCli(args.url)
    cli._print_header("Server Health Check")
    
    result = cli.health()
    
    headers = ["Service", "Status", "Details"]
    rows = []
    
    if "status" in result:
        rows.append(["Overall", result["status"], ""])
    
    if "services" in result:
        for service, health_info in result["services"].items():
            status = health_info.get("status", "unknown")
            details = f"Response time: {health_info.get('response_time', 'N/A')}ms"
            rows.append([service, status, details])
    
    cli.formatter.print_table(headers, rows)
    
    if "timestamp" in result:
        if HAS_RICH:
            console.print(f"\n[dim]Checked at: {result['timestamp']}[/dim]")
        else:
            print(f"\n{Fore.LIGHTBLACK_EX}Checked at: {result['timestamp']}{Style.RESET_ALL}")
    
    cli._print_success("Health check complete")


def cmd_query(args):
    """Handle query command."""
    cli = MVPCli(args.url)
    
    cli._print_header("Query Processing")
    cli._print_info(f"Query: {args.query}")
    
    result = cli.query(args.query, show_progress=True)
    
    cli._print_header("Response")
    
    if "text" in result:
        cli.formatter.print_panel(result["text"], "Response", "green")
    
    if "status" in result:
        status_color = "green" if result["status"] == "completed" else "yellow"
        cli.formatter.print_colored(f"Status: {result['status']}", status_color)
    
    if "error" in result and result["error"]:
        cli.formatter.print_panel(result["error"], "Error", "red")
    
    if hasattr(args, 'verbose') and args.verbose:
        cli.formatter.print_colored("Full Response:", "white")
        cli.formatter.print_json(result)
    
    if result.get("status") == "completed":
        cli._print_success("Query processed successfully")
    else:
        cli._print_warning(f"Query completed with status: {result.get('status')}")


def cmd_tools(args):
    """Handle tools list command."""
    cli = MVPCli(args.url)
    cli._print_header("Available MCP Tools")
    
    result = cli.list_tools()
    
    if "tools" in result and result["tools"]:
        headers = ["Tool Name", "Description", "Parameters"]
        rows = []
        
        for tool in result["tools"]:
            name = tool.get('name', 'N/A')
            description = tool.get('description', 'No description')
            params = extract_parameters_from_schema(tool.get("inputSchema", {}))
            rows.append([name, description, params])
        
        cli.formatter.print_table(headers, rows)
        
        if HAS_RICH:
            console.print(f"\n[dim]Total tools: {len(result['tools'])}[/dim]")
        else:
            print(f"\n{Fore.LIGHTBLACK_EX}Total tools: {len(result['tools'])}{Style.RESET_ALL}")
        
        cli._print_success(f"Found {len(result['tools'])} tools")
    else:
        cli._print_warning("No tools found")
        cli.formatter.print_json(result)


def cmd_invoke(args):
    """Handle tool invocation command."""
    cli = MVPCli(args.url)
    
    arguments = parse_key_value_args(args.args, cli)
    
    cli._print_header("Tool Invocation")
    cli._print_info(f"Tool: {args.tool}")
    
    if arguments:
        cli.formatter.print_colored("Arguments:", "cyan")
        cli.formatter.print_json(arguments)
    
    result = cli.invoke_tool(args.tool, arguments, show_progress=True)
    
    cli._print_header("Result")
    
    if "content" in result:
        for content_item in result["content"]:
            content_type = content_item.get("type", "text")
            content_text = content_item.get("text", "")
            border_style = "red" if content_type == "error" else "green"
            title = "Error" if content_type == "error" else "Output"
            cli.formatter.print_panel(content_text, title, border_style)
    
    if "isError" in result:
        if result["isError"]:
            cli._print_error("Tool execution failed")
        else:
            cli._print_success("Tool executed successfully")
    
    cli.formatter.print_colored("Full Response:", "white")
    cli.formatter.print_json(result)


def cmd_stream(args):
    """Handle SSE streaming command."""
    cli = MVPCli(args.url)
    cli._print_header("SSE Event Streaming")
    cli.stream_events()


def main():
    """Main entry point for the CLI."""
    parser = argparse.ArgumentParser(
        description="A2A + MCP MVP CLI - Interact with the multi-agent system",
        formatter_class=argparse.RawDescriptionHelpFormatter,
        epilog="""
Examples:
  # Check server health
  python mvp_cli.py health
  
  # Send a query to the orchestrator
  python mvp_cli.py query "What is AI?"
  
  # List available tools
  python mvp_cli.py tools
  
  # Invoke a tool
  python mvp_cli.py invoke web_search query="AI trends"
  
  # Stream real-time events
  python mvp_cli.py stream
        """
    )
    
    parser.add_argument(
        "--url",
        default="http://localhost:8080",
        help="Base URL of the MVP server (default: http://localhost:8080)"
    )
    
    subparsers = parser.add_subparsers(dest="command", help="Available commands")
    
    # Health command
    health_parser = subparsers.add_parser("health", help="Check server health")
    health_parser.set_defaults(func=cmd_health)
    
    # Query command
    query_parser = subparsers.add_parser("query", help="Send a query to the orchestrator")
    query_parser.add_argument("query", help="Query text to send")
    query_parser.add_argument("-v", "--verbose", action="store_true", help="Show full response details")
    query_parser.set_defaults(func=cmd_query)
    
    # Tools command
    tools_parser = subparsers.add_parser("tools", help="List available MCP tools")
    tools_parser.set_defaults(func=cmd_tools)
    
    # Invoke command
    invoke_parser = subparsers.add_parser("invoke", help="Invoke a specific MCP tool")
    invoke_parser.add_argument("tool", help="Name of the tool to invoke")
    invoke_parser.add_argument("args", nargs="*", help="Tool arguments as key=value pairs (e.g., query=AI trends)")
    invoke_parser.set_defaults(func=cmd_invoke)
    
    # Stream command
    stream_parser = subparsers.add_parser("stream", help="Stream SSE events from the server")
    stream_parser.add_argument("--raw", action="store_true", help="Show raw event data without formatting")
    stream_parser.set_defaults(func=cmd_stream)
    
    args = parser.parse_args()
    
    if not args.command:
        parser.print_help()
        sys.exit(1)
    
    args.func(args)


if __name__ == "__main__":
    main()
