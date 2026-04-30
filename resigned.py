# 使用提醒:
# 1. xbot包提供软件自动化、数据表格、Excel、日志、AI等功能
# 2. package包提供访问当前应用数据的功能，如获取元素、访问全局变量、获取资源文件等功能
# 3. 当此模块作为流程独立运行时执行main函数
# 4. 可视化流程中可以通过"调用模块"的指令使用此模块

import xbot
from xbot import print, sleep
from .import package
from .package import variables as glv
import os
from collections import defaultdict
from typing import List
import pandas as pd

class TreeNode:
    """表示组织架构树的节点"""
    
    def __init__(self, name: str):
        self.name = name
        self.count = 0
        self.children = {}
        self.employees = []  # 存储该节点下的员工信息：[(工号, 姓名, 邮箱), ...]
    
    def insert_path(self, path: List[str], employee_info: tuple = None):
        """将路径插入到树中
        
        Args:
            path: 组织架构路径
            employee_info: 员工信息元组(工号, 姓名, 邮箱)
        """
        self.count += 1
        if not path:
            # 如果是叶子节点，添加员工信息
            if employee_info:
                self.employees.append(employee_info)
            return
            
        child_name = path[0]
        if child_name not in self.children:
            self.children[child_name] = TreeNode(child_name)
            
        # 递归插入剩余路径
        self.children[child_name].insert_path(path[1:], employee_info)
    
    def generate_markdown_tree(self, indent: int = 0) -> str:
        """生成树形Markdown"""
        markdown = ""
        
        # 添加缩进
        indent_str = "  " * indent
        
        # 显示当前节点
        markdown += f"{indent_str}- {self.name} ({self.count})\n"
        
        # 显示员工信息（如果是叶子节点且有员工）
        if not self.children and self.employees:
            emp_indent_str = "  " * (indent + 1)
            for emp_id, emp_name, emp_email in self.employees:
                if emp_email:
                    markdown += f"{emp_indent_str}  - {emp_id} {emp_name} ({emp_email})\n"
                else:
                    markdown += f"{emp_indent_str}  - {emp_id} {emp_name}\n"
        
        # 递归处理子节点
        for child in self.children.values():
            markdown += child.generate_markdown_tree(indent + 1)
        
        return markdown

    def generate_html_tree(self, indent: int = 0) -> str:
        """生成HTML格式的可折叠树形结构"""
        html = ""
        
        # 显示当前节点 - 只要有员工信息或子部门就使用可折叠节点
        if self.children or self.employees:
            # 移除open属性，默认就是未展开状态
            html += f"<details>\n"
            html += f"<summary>{self.name} ({self.count})</summary>\n"
        else:
            html += f"<div>{self.name} ({self.count})</div>\n"
        
        # 显示员工信息（如果有员工）
        if self.employees:
            html += "<ul class='employee-list'>\n"
            for emp_id, emp_name, emp_email in self.employees:
                if emp_email:
                    html += f"<li class='employee-item'>{emp_id} - {emp_name} ({emp_email})</li>\n"
                else:
                    html += f"<li class='employee-item'>{emp_id} - {emp_name}</li>\n"
            html += "</ul>\n"
        
        # 递归处理子节点
        if self.children:
            html += f"<ul class='tree'>\n"
            for child in self.children.values():
                html += f"<li>{child.generate_html_tree(indent + 1)}</li>\n"
            html += "</ul>\n"
            html += "</details>\n"
        # 如果没有子部门但有员工信息，也要关闭details标签
        elif self.employees:
            html += "</details>\n"
        
        return html

def _generate_org_report(employees: List[tuple], output_file: str = "org_report.html") -> bool:
    """
    统计各层级人员数量并生成HTML格式的可折叠树形报告
    
    Args:
        employees: 员工信息列表，每个元素为：
                  (工号, 姓名, 邮箱, 部门路径列表)
        output_file: 输出文件名
    
    Returns:
        bool: 是否成功生成报告
    """
    try:
        # 构建组织架构树
        root = TreeNode("公司架构")
        
        # 遍历所有员工信息
        for emp_id, emp_name, emp_email, dept_path in employees:
            # 将员工信息插入到树中
            root.insert_path(dept_path, (emp_id, emp_name, emp_email))
        
        # 生成HTML内容
        html = "<!DOCTYPE html>\n"
        html += "<html lang='zh-CN'>\n"
        html += "<head>\n"
        html += "    <meta charset='UTF-8'>\n"
        html += "    <meta name='viewport' content='width=device-width, initial-scale=1.0'>\n"
        html += "    <title>离职人员组织架构统计</title>\n"
        html += "    <style>\n"
        html += "        /* 全局样式 */\n"
        html += "        * {\n"
        html += "            margin: 0;\n"
        html += "            padding: 0;\n"
        html += "            box-sizing: border-box;\n"
        html += "        }\n"
        html += "        \n"
        html += "        body {\n"
        html += "            font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif;\n"
        html += "            line-height: 1.6;\n"
        html += "            color: #333;\n"
        html += "            background-color: #f5f7fa;\n"
        html += "            padding: 20px;\n"
        html += "        }\n"
        html += "        \n"
        html += "        /* 容器和页眉 */\n"
        html += "        .container {\n"
        html += "            max-width: 1200px;\n"
        html += "            margin: 0 auto;\n"
        html += "            background: white;\n"
        html += "            border-radius: 10px;\n"
        html += "            box-shadow: 0 4px 20px rgba(0, 0, 0, 0.08);\n"
        html += "            overflow: hidden;\n"
        html += "        }\n"
        html += "        \n"
        html += "        .header {\n"
        html += "            background: linear-gradient(135deg, #e53e3e 0%, #c53030 100%); /* 使用红色渐变表示离职 */\n"
        html += "            color: white;\n"
        html += "            padding: 30px;\n"
        html += "            text-align: center;\n"
        html += "        }\n"
        html += "        \n"
        html += "        .header h1 {\n"
        html += "            font-size: 2.5em;\n"
        html += "            margin-bottom: 10px;\n"
        html += "            font-weight: 700;\n"
        html += "        }\n"
        html += "        \n"
        html += "        .header p {\n"
        html += "            font-size: 1.1em;\n"
        html += "            opacity: 0.9;\n"
        html += "            margin: 0;\n"
        html += "        }\n"
        html += "        \n"
        html += "        /* 内容区域 */\n"
        html += "        .content {\n"
        html += "            padding: 30px;\n"
        html += "        }\n"
        html += "        \n"
        html += "        /* 树形结构样式 */\n"
        html += "        .tree {\n"
        html += "            margin-left: 0;\n"
        html += "            padding-left: 20px;\n"
        html += "            list-style: none;\n"
        html += "        }\n"
        html += "        \n"
        html += "        details {\n"
        html += "            margin: 8px 0;\n"
        html += "            border: 1px solid #fed7d7; /* 浅红色边框 */\n"
        html += "            border-radius: 10px;\n"
        html += "            overflow: hidden;\n"
        html += "            transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);\n"
        html += "            background: white;\n"
        html += "        }\n"
        html += "        \n"
        html += "        details:hover {\n"
        html += "            box-shadow: 0 6px 20px rgba(229, 62, 62, 0.15); /* 红色阴影 */\n"
        html += "            border-color: #fc8181; /* 更深的红色边框 */\n"
        html += "            transform: translateY(-1px);\n"
        html += "        }\n"
        html += "        \n"
        html += "        summary {\n"
        html += "            cursor: pointer;\n"
        html += "            padding: 14px 20px;\n"
        html += "            font-weight: 600;\n"
        html += "            font-size: 1.05em;\n"
        html += "            background: linear-gradient(135deg, #fef2f2 0%, #fed7d7 100%); /* 淡红色渐变 */\n"
        html += "            color: #742a2a; /* 深红色文字 */\n"
        html += "            position: relative;\n"
        html += "            outline: none;\n"
        html += "            list-style: none;\n"
        html += "            transition: all 0.3s ease;\n"
        html += "        }\n"
        html += "        \n"
        html += "        summary:hover {\n"
        html += "            background: linear-gradient(135deg, #fed7d7 0%, #fcc0c0 100%); /* 悬停时更深的红色 */\n"
        html += "        }\n"
        html += "        \n"
        html += "        summary::-webkit-details-marker {\n"
        html += "            display: none;\n"
        html += "        }\n"
        html += "        \n"
        html += "        summary::marker {\n"
        html += "            display: none;\n"
        html += "        }\n"
        html += "        \n"
        html += "        /* 箭头样式 */\n"
        html += "        .tree details > summary::before {\n"
        html += "            content: '▶';\n"  # 未展开：右箭头
        html += "            display: inline-block;\n"
        html += "            margin-right: 10px;\n"
        html += "            font-size: 0.9em;\n"
        html += "            color: #e53e3e; /* 红色箭头 */\n"
        html += "            width: 12px;\n"
        html += "            text-align: center;\n"
        html += "            transition: transform 0.3s ease;\n"
        html += "        }\n"
        html += "        \n"
        html += "        .tree details[open] > summary::before {\n"
        html += "            content: '▼';\n"  # 展开：下箭头
        html += "            color: #c53030; /* 深红色箭头 */\n"
        html += "        }\n"
        html += "        \n"
        html += "        details[open] > summary {\n"
        html += "            background: linear-gradient(135deg, #fff5f5 0%, #fed7d7 100%); /* 展开：淡红渐变 */\n"
        html += "        }\n"
        html += "        \n"
        html += "        /* 为展开的整个框添加淡淡的背景色 */\n"
        html += "        details[open] {\n"
        html += "            background: #fff5f5; /* 淡红色背景 */\n"
        html += "            border-color: #e53e3e; /* 红色边框 */\n"
        html += "            border-width: 1px;\n"
        html += "            box-shadow: 0 4px 15px rgba(229, 62, 62, 0.1);\n"
        html += "        }\n"
        html += "        \n"
        html += "        /* 员工列表样式 */\n"
        html += "        .employee-list {\n"
        html += "            margin-left: 40px;\n"
        html += "            margin-top: 12px;\n"
        html += "            margin-bottom: 12px;\n"
        html += "            padding: 0;\n"
        html += "            list-style: none;\n"
        html += "        }\n"
        html += "        \n"
        html += "        .employee-item {\n"
        html += "            color: #475569;\n"
        html += "            margin: 6px 0;\n"
        html += "            padding: 10px 16px;\n"
        html += "            background: white;\n"
        html += "            border-radius: 8px;\n"
        html += "            font-size: 0.98em;\n"
        html += "            border-left: 3px solid #e53e3e; /* 红色左边界 */\n"
        html += "            box-shadow: 0 2px 6px rgba(229, 62, 62, 0.08); /* 红色阴影 */\n"
        html += "            transition: all 0.3s ease;\n"
        html += "        }\n"
        html += "        \n"
        html += "        .employee-item:hover {\n"
        html += "            background: #fef2f2; /* 淡红色背景 */\n"
        html += "            margin-left: 8px;\n"
        html += "            box-shadow: 0 4px 12px rgba(229, 62, 62, 0.12);\n"
        html += "        }\n"
        html += "        \n"
        html += "        /* 状态标签样式 */\n"
        html += "        .status {\n"
        html += "            color: #e53e3e; /* 红色文字 */\n"
        html += "            font-weight: normal;\n"
        html += "            font-size: 0.9em;\n"
        html += "            background-color: #fff5f5; /* 淡红色背景 */\n"
        html += "            padding: 2px 6px;\n"
        html += "            border-radius: 4px;\n"
        html += "            border: 1px solid #fed7d7; /* 红色边框 */\n"
        html += "        }\n"
        html += "        \n"
        html += "        /* 统计表格样式 */\n"
        html += "        .stats-section {\n"
        html += "            margin-top: 50px;\n"
        html += "            padding-top: 30px;\n"
        html += "            border-top: 2px solid #fed7d7; /* 红色分隔线 */\n"
        html += "        }\n"
        html += "        \n"
        html += "        .stats-section h2 {\n"
        html += "            color: #2c3e50;\n"
        html += "            margin-bottom: 20px;\n"
        html += "            font-size: 1.8em;\n"
        html += "            font-weight: 600;\n"
        html += "        }\n"
        html += "        \n"
        html += "        table {\n"
        html += "            border-collapse: collapse;\n"
        html += "            width: 100%;\n"
        html += "            max-width: 500px;\n"
        html += "            background: white;\n"
        html += "            border-radius: 8px;\n"
        html += "            overflow: hidden;\n"
        html += "            box-shadow: 0 2px 10px rgba(0, 0, 0, 0.05);\n"
        html += "        }\n"
        html += "        \n"
        html += "        th {\n"
        html += "            background: linear-gradient(135deg, #e53e3e 0%, #c53030 100%); /* 红色表头 */\n"
        html += "            color: white;\n"
        html += "            padding: 14px 16px;\n"
        html += "            text-align: left;\n"
        html += "            font-weight: 600;\n"
        html += "            font-size: 0.95em;\n"
        html += "            text-transform: uppercase;\n"
        html += "            letter-spacing: 0.5px;\n"
        html += "        }\n"
        html += "        \n"
        html += "        td {\n"
        html += "            padding: 14px 16px;\n"
        html += "            text-align: left;\n"
        html += "            border-bottom: 1px solid #e1e8ed;\n"
        html += "            color: #555;\n"
        html += "        }\n"
        html += "        \n"
        html += "        tr:last-child td {\n"
        html += "            border-bottom: none;\n"
        html += "        }\n"
        html += "        \n"
        html += "        tr:hover {\n"
        html += "            background: #f8f9fa;\n"
        html += "        }\n"
        html += "        \n"
        html += "        /* 响应式设计 */\n"
        html += "        @media (max-width: 768px) {\n"
        html += "            .header h1 {\n"
        html += "                font-size: 2em;\n"
        html += "            }\n"
        html += "            \n"
        html += "            .content {\n"
        html += "                padding: 20px;\n"
        html += "            }\n"
        html += "            \n"
        html += "            summary {\n"
        html += "                padding: 10px 14px;\n"
        html += "            }\n"
        html += "            \n"
        html += "            .employee-list {\n"
        html += "                margin-left: 20px;\n"
        html += "            }\n"
        html += "        }\n"
        html += "    </style>\n"
        html += "</head>\n"
        html += "<body>\n"
        html += "    <div class='container'>\n"
        html += "        <div class='header'>\n"
        html += "            <h1>离职人员组织架构统计</h1>\n"
        html += "            <p>每个节点后的数字表示该节点下的离职人数（包括所有子节点）</p>\n"
        html += "        </div>\n"
        html += "        \n"
        html += "        <div class='content'>\n"
        html += "            <div class='tree'>\n"
        
        # 对根节点的直接子节点进行自定义排序
        # 自定义排序规则：集团总部 -> DREAME -> 孵化集群(按序号) -> 外部顾问、追觅工厂
        def custom_sort_key(node):
            name = node.name
            # 前两位特殊处理
            if name == "集团总部":
                return (0, "集团总部")
            if name == "DREAME":
                return (1, "DREAME")
            # 最后两位特殊处理
            if name in ["外部顾问", "追觅工厂"]:
                return (3, name)
            # 处理孵化集群，提取序号
            if "孵化集群" in name:
                # 提取数字部分
                import re
                match = re.search(r'^(\d+|一|二|三|四|五|六|七|八|九|十|十一|十二|十三|十四|十五|十六|十七|十八|十九|二十)号', name)
                if match:
                    num_str = match.group(1)
                    # 转换中文数字为阿拉伯数字
                    chinese_to_num = {
                       "一":1, "二": 2, "三": 3, "四": 4, "五": 5, "六": 6, "七": 7, "八": 8, "九": 9,
                        "十": 10, "十一": 11, "十二": 12, "十三": 13, "十四": 14,
                        "十五": 15, "十六": 16, "十七": 17, "十八": 18, "十九": 19, "二十": 20
                    }
                    if num_str in chinese_to_num:
                        return (2, chinese_to_num[num_str], name)
                    else:
                        try:
                            return (2, int(num_str), name)
                        except ValueError:
                            return (2, 999, name)  # 无法解析的数字放在最后
            # 默认情况
            return (2, 999, name)
        
        # 将children字典转换为排序后的列表，然后重新构建字典
        sorted_children = {child.name: child for child in sorted(root.children.values(), key=custom_sort_key)}
        root.children = sorted_children
        # 生成完整的组织架构树（可展开/关闭）
        html += root.generate_html_tree()
        
        html += "            </div>\n"
        
                 # 按层级统计
        level_count = defaultdict(int)
        for _, _, _, dept_path in employees:
            level_count[len(dept_path)] += 1
        
        html += "            <div class='stats-section'>\n"
        html += "                <h2>层级统计</h2>\n"
        html += "                <table>\n"
        html += "                    <thead>\n"
        html += "                        <tr>\n"
        html += "                            <th>层级</th>\n"
        html += "                            <th>人数</th>\n"
        html += "                        </tr>\n"
        html += "                    </thead>\n"
        html += "                    <tbody>\n"
        
        # 添加总人数行
        html += f"                        <tr>\n"
        html += f"                            <td>总人数</td>\n"
        html += f"                            <td>{root.count}</td>\n"
        html += f"                        </tr>\n"
        
        # 添加一级部门数
        html += f"                        <tr>\n"
        html += f"                            <td>一级部门数</td>\n"
        html += f"                            <td>{len(root.children)}</td>\n"
        html += f"                        </tr>\n"
        
        # 按层级顺序输出各层级人数
        max_level = max(level_count.keys()) if level_count else 0
        if max_level > 0:
            for i in range(1, max_level + 1):
                count = level_count.get(i, 0)
                html += f"                        <tr><td>第{i}级</td><td>{count}</td></tr>\n"
        
        html += "                    </tbody>\n"
        html += "                </table>\n"
        html += "            </div>\n"
        
        # 写入文件
        with open(output_file, "w", encoding="utf-8") as f:
            f.write(html)
        
        return True
        
    except Exception as e:
        print(f"生成离职人员报告失败: {e}")
        return False



def _extract_employee_data(file_path, sheet_name):
    """
    提取Excel中的员工数据，包括工号、姓名、邮箱和部门信息
    
    Args:
        file_path (str): Excel文件路径
        sheet_name (str): 工作表名称
    
    Returns:
        list: 包含员工信息和部门路径的列表，每个元素为：
              (工号, 姓名, 邮箱, 部门路径列表)
    """
    try:
        # 读取Excel文件的指定sheet
        df = pd.read_excel(file_path, sheet_name=sheet_name)
        
        result_array = []
        
        # 获取工号列（索引0）、姓名列（索引1）、部门列（索引2）和邮箱列（索引4，第五列）
        id_column = df.iloc[:, 0].fillna('').astype(str)
        name_column = df.iloc[:, 1].fillna('').astype(str)
        dept_column = df.iloc[:, 2].fillna('').astype(str)
        email_column = df.iloc[:, 4].fillna('').astype(str)  # 第五列是邮箱
        
        # 遍历每一行数据
        for i in range(len(df)):
            emp_id = id_column.iloc[i].strip()
            emp_name = name_column.iloc[i].strip()
            dept = dept_column.iloc[i].strip()
            emp_email = email_column.iloc[i].strip()
            
            # 跳过空行（工号和部门都不能为空）
            if not emp_id or not dept:
                continue
            
            # 分割部门路径
            if '\n' in dept:
                # 如果部门有换行符，取第一个非空行
                dept_parts = dept.split('\n')
                for part in dept_parts:
                    if part.strip():
                        dept = part.strip()
                        break
            
            # 按"-"分割部门路径
            dept_path = dept.split('-')
            # 过滤空字符串
            dept_path = [d.strip() for d in dept_path if d.strip()]
            
            if dept_path:
                result_array.append((emp_id, emp_name, emp_email, dept_path))
        
        return result_array
    
    except Exception as e:
        print(f"读取Excel文件出错: {e}")
        return []

def generate_org_report(srcpath,sheet_name):
    # 获取输入文件所在的目录
    file_directory = os.path.dirname(srcpath)
    
    # 获取目录的最后一级名称
    directory_name = os.path.basename(file_directory)
    
    # 拼接生成org_report_目录名称.html的全路径
    org_report_filename = f"org_report_{directory_name}.html"
    org_report_path = os.path.join(file_directory, org_report_filename)

    # 提取员工信息：工号、姓名、邮箱和部门路径
    employees = _extract_employee_data(srcpath, sheet_name)
    success = _generate_org_report(employees,org_report_path)  # 现在默认生成org_report.html
    if success:
        print("组织架构报告生成成功!")
    else:
        print("组织架构报告生成失败!")


    
    
	
def main(args):
    pass
